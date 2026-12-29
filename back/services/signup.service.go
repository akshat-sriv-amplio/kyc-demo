package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	// Replace with your actual Go module path.
	"back/data"
)

var (
	ErrInvalidSignupToken = errors.New("invalid signup verification token")
	ErrExpiredSignupToken = errors.New("signup verification token expired")
	ErrUsedSignupToken    = errors.New("signup verification token already used")
	ErrInvalidChallenge   = errors.New("invalid signup challenge")
	ErrInvestorExists     = errors.New("investor already exists")
)

// Interface
type SignupService interface {
	CompleteSignup(
		ctx context.Context,
		tokenHash []byte,
	) (*data.Investor, error)
}

// Struct
type signupService struct {
	db *pgxpool.Pool
}

// Constructor
func NewSignupService(db *pgxpool.Pool) SignupService {
	return &signupService{
		db: db,
	}
}

// CompleteSignup validates and consumes the signup verification token
// and creates the investor within one PostgreSQL transaction.
func (s *signupService) CompleteSignup(
	ctx context.Context,
	tokenHash []byte,
) (*data.Investor, error) {

	if len(tokenHash) != 32 {
		return nil, ErrInvalidSignupToken
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin signup transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock the challenge so concurrent requests cannot consume
	// the same signup verification token.
	var challengeID int64
	var mobileNumber string
	var investorType *string
	var verifiedAt *time.Time
	var tokenExpiresAt *time.Time
	var tokenConsumedAt *time.Time

	query := `
		SELECT
			id,
			mobile_number,
			investor_type,
			verified_at,
			verification_token_expires_at,
			verification_token_consumed_at
		FROM otp_challenges
		WHERE verification_token_hash = $1
		  AND purpose = 'SIGNUP'
		FOR UPDATE
	`

	err = tx.QueryRow(ctx, query, tokenHash).Scan(
		&challengeID,
		&mobileNumber,
		&investorType,
		&verifiedAt,
		&tokenExpiresAt,
		&tokenConsumedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidSignupToken
		}

		return nil, fmt.Errorf("failed to retrieve signup challenge: %w", err)
	}

	// The OTP must have been successfully verified.
	if verifiedAt == nil {
		return nil, ErrInvalidChallenge
	}

	// Check whether the token has already been consumed.
	if tokenConsumedAt != nil {
		return nil, ErrUsedSignupToken
	}

	// Check token expiry.
	if tokenExpiresAt == nil {
		return nil, ErrExpiredSignupToken
	}

	var isExpired bool

	err = tx.QueryRow(
		ctx,
		`SELECT $1::timestamptz <= NOW()`,
		*tokenExpiresAt,
	).Scan(&isExpired)

	if err != nil {
		return nil, fmt.Errorf("failed to check token expiry: %w", err)
	}

	if isExpired {
		return nil, ErrExpiredSignupToken
	}

	if investorType == nil || *investorType == "" {
		return nil, ErrInvalidChallenge
	}

	// Consume the signup verification token.
	tag, err := tx.Exec(
		ctx,
		`
		UPDATE otp_challenges
		SET verification_token_consumed_at = NOW()
		WHERE id = $1
		  AND verification_token_consumed_at IS NULL
		  AND verification_token_expires_at > NOW()
		`,
		challengeID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to consume signup token: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return nil, ErrUsedSignupToken
	}

	// Create the investor using the mobile number and investor type
	// stored in the original OTP challenge.
	insertQuery := `
		INSERT INTO investors (
			mobile_number,
			investor_type,
			mobile_verified_at
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			mobile_number,
			investor_type,
			mobile_verified_at,
			kyc_status,
			created_at,
			updated_at
	`

	var investor data.Investor

	err = tx.QueryRow(
		ctx,
		insertQuery,
		mobileNumber,
		*investorType,
		*verifiedAt,
	).Scan(
		&investor.ID,
		&investor.MobileNumber,
		&investor.InvestorType,
		&investor.MobileVerifiedAt,
		&investor.KYCStatus,
		&investor.CreatedAt,
		&investor.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidChallenge
		}

		// Handle duplicate mobile number.
		if isUniqueViolation(err) {
			return nil, ErrInvestorExists
		}

		return nil, fmt.Errorf("failed to create investor: %w", err)
	}

	// Both token consumption and investor creation succeed together.
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit signup transaction: %w", err)
	}

	return &investor, nil
}

// isUniqueViolation checks PostgreSQL unique constraint violations.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
