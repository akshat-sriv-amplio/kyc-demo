package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"back/data"
)

const (
	OTPPurposeSignup = "SIGNUP"
	OTPPurposeLogin  = "LOGIN"
)

var (
	ErrOTPChallengeNotFound = errors.New("OTP challenge not found")
	ErrOTPChallengeExpired  = errors.New("OTP challenge expired")
	ErrOTPChallengeConsumed = errors.New("OTP challenge already consumed")
	ErrOTPMaxAttempts       = errors.New("maximum OTP attempts reached")
	ErrOTPResendCooldown    = errors.New("Please wait before requesting another OTP.")
)

// Interface
type OTPService interface {
	CreateChallenge(
		ctx context.Context,
		mobileNumber string,
		investorType *string,
		purpose string,
		otpHash []byte,
		expiresAt time.Time,
		resendCooldown time.Duration,
	) (*data.OTPChallenge, error)

	GetLatestChallenge(
		ctx context.Context,
		mobileNumber string,
		purpose string,
	) (*data.OTPChallenge, error)

	IncrementAttempts(
		ctx context.Context,
		challengeID int64,
		maxAttempts int,
	) (bool, error)

	MarkOTPVerified(
		ctx context.Context,
		challengeID int64,
		tokenHash []byte,
		tokenExpiresAt time.Time,
	) error

	MarkLoginOTPVerified(
		ctx context.Context,
		challengeID int64,
	) error
}

// Container
type otpService struct {
	db *pgxpool.Pool
}

// Constructor
func NewOTPService(db *pgxpool.Pool) OTPService {
	return &otpService{
		db: db,
	}
}

// CreateChallenge invalidates previous unused challenges for the same
// mobile number and purpose, then creates a new challenge.
func (s *otpService) CreateChallenge(
	ctx context.Context,
	mobileNumber string,
	investorType *string,
	purpose string,
	otpHash []byte,
	expiresAt time.Time,
	resendCooldown time.Duration,
) (*data.OTPChallenge, error) {

	if purpose != OTPPurposeSignup && purpose != OTPPurposeLogin {
		return nil, errors.New("invalid OTP purpose")
	}

	if purpose == OTPPurposeSignup && investorType == nil {
		return nil, errors.New("investor type is required for signup")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin OTP challenge transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Serialize challenge creation for the same mobile number and purpose.
	_, err = tx.Exec(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
		mobileNumber,
		purpose,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to lock OTP challenge creation: %w", err)
	}

	var latestCreatedAt time.Time

	err = tx.QueryRow(
		ctx,
		`
    SELECT created_at
    FROM otp_challenges
    WHERE mobile_number = $1
      AND purpose = $2
    ORDER BY created_at DESC, id DESC
    LIMIT 1
    `,
		mobileNumber,
		purpose,
	).Scan(&latestCreatedAt)

	if err == nil {
		elapsed := time.Since(latestCreatedAt)

		if elapsed < resendCooldown {
			remaining := resendCooldown - elapsed

			return nil, fmt.Errorf(
				"%w: retry after %d seconds",
				ErrOTPResendCooldown,
				int(remaining.Seconds())+1,
			)
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf(
			"failed to check OTP resend cooldown: %w",
			err,
		)
	}

	// Invalidate previous unused challenges.
	_, err = tx.Exec(
		ctx,
		`
		UPDATE otp_challenges
		SET consumed_at = NOW()
		WHERE mobile_number = $1
		  AND purpose = $2
		  AND consumed_at IS NULL
		`,
		mobileNumber,
		purpose,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to invalidate previous OTP challenges: %w", err)
	}

	query := `
		INSERT INTO otp_challenges (
			mobile_number,
			investor_type,
			purpose,
			otp_hash,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING
			id,
			mobile_number,
			investor_type,
			purpose,
			otp_hash,
			expires_at,
			attempts,
			consumed_at,
			verified_at,
			verification_token_hash,
			verification_token_expires_at,
			verification_token_consumed_at,
			created_at
	`

	var challenge data.OTPChallenge

	err = tx.QueryRow(
		ctx,
		query,
		mobileNumber,
		investorType,
		purpose,
		otpHash,
		expiresAt,
	).Scan(
		&challenge.ID,
		&challenge.MobileNumber,
		&challenge.InvestorType,
		&challenge.Purpose,
		&challenge.OTPHash,
		&challenge.ExpiresAt,
		&challenge.Attempts,
		&challenge.ConsumedAt,
		&challenge.VerifiedAt,
		&challenge.VerificationTokenHash,
		&challenge.VerificationTokenExpiresAt,
		&challenge.VerificationTokenConsumedAt,
		&challenge.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create OTP challenge: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit OTP challenge: %w", err)
	}

	return &challenge, nil
}

// GetLatestChallenge retrieves the most recently created challenge
// for a mobile number and purpose.
func (s *otpService) GetLatestChallenge(
	ctx context.Context,
	mobileNumber string,
	purpose string,
) (*data.OTPChallenge, error) {

	query := `
		SELECT
			id,
			mobile_number,
			investor_type,
			purpose,
			otp_hash,
			expires_at,
			attempts,
			consumed_at,
			verified_at,
			verification_token_hash,
			verification_token_expires_at,
			verification_token_consumed_at,
			created_at
		FROM otp_challenges
		WHERE mobile_number = $1
		  AND purpose = $2
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`

	var challenge data.OTPChallenge

	err := s.db.QueryRow(
		ctx,
		query,
		mobileNumber,
		purpose,
	).Scan(
		&challenge.ID,
		&challenge.MobileNumber,
		&challenge.InvestorType,
		&challenge.Purpose,
		&challenge.OTPHash,
		&challenge.ExpiresAt,
		&challenge.Attempts,
		&challenge.ConsumedAt,
		&challenge.VerifiedAt,
		&challenge.VerificationTokenHash,
		&challenge.VerificationTokenExpiresAt,
		&challenge.VerificationTokenConsumedAt,
		&challenge.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOTPChallengeNotFound
		}

		return nil, fmt.Errorf("failed to get latest OTP challenge: %w", err)
	}

	return &challenge, nil
}

// IncrementAttempts atomically increments the failed OTP attempt count.
// Returns false when the challenge is no longer eligible for attempts.
func (s *otpService) IncrementAttempts(
	ctx context.Context,
	challengeID int64,
	maxAttempts int,
) (bool, error) {

	if maxAttempts <= 0 {
		return false, errors.New("maximum attempts must be greater than zero")
	}

	tag, err := s.db.Exec(
		ctx,
		`
		UPDATE otp_challenges
		SET attempts = attempts + 1
		WHERE id = $1
		  AND consumed_at IS NULL
		  AND expires_at > NOW()
		  AND attempts < $2
		`,
		challengeID,
		maxAttempts,
	)

	if err != nil {
		return false, fmt.Errorf("failed to increment OTP attempts: %w", err)
	}

	return tag.RowsAffected() == 1, nil
}

// MarkOTPVerified consumes the OTP and stores the signup verification token hash.
// The conditional UPDATE prevents concurrent requests from verifying the same OTP.
func (s *otpService) MarkOTPVerified(
	ctx context.Context,
	challengeID int64,
	tokenHash []byte,
	tokenExpiresAt time.Time,
) error {

	if len(tokenHash) == 0 {
		return errors.New("verification token hash is required")
	}

	tag, err := s.db.Exec(
		ctx,
		`
		UPDATE otp_challenges
		SET
			consumed_at = NOW(),
			verified_at = NOW(),
			verification_token_hash = $2,
			verification_token_expires_at = $3
		WHERE id = $1
		  AND consumed_at IS NULL
		  AND verified_at IS NULL
		  AND expires_at > NOW()
		`,
		challengeID,
		tokenHash,
		tokenExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("failed to mark OTP as verified: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errors.New("OTP challenge is expired, consumed, or already verified")
	}

	return nil
}

// It consumes Login OTP and marks it verified
// as of now
func (s *otpService) MarkLoginOTPVerified(
	ctx context.Context,
	challengeID int64,
) error {

	tag, err := s.db.Exec(
		ctx,
		`
			UPDATE otp_challenges
			SET
				consumed_at = NOW(),
				verified_at = NOW()
			WHERE id=$1
			AND purpose = $2
			AND consumed_at IS NULL
			AND verified_at IS NULL
			AND expires_at > NOW()
		`,
		challengeID,
		OTPPurposeLogin,
	)

	if err != nil {
		return fmt.Errorf("Failed to mark login OTP as verified : %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errors.New("Login OTP challenge is expired, consumed or already verified !")
	}

	return nil
}
