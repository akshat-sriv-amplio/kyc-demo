package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"back/data"
)

// Interface
type InvestorService interface {
	GetByMobileNumber(
		ctx context.Context,
		mobileNumber string,
	) (*data.Investor, error)

	GetByID(
		ctx context.Context,
		investorId int64,
	) (*data.Investor, error)

	CreateInvestor(
		ctx context.Context,
		mobileNumber string,
		investorType string,
	) (*data.Investor, error)
}

// db connection ingestion in this class.
type investorService struct {
	db *pgxpool.Pool
}

// Constructor
func NewInvestorService(db *pgxpool.Pool) InvestorService {
	return &investorService{
		db: db,
	}
}

// Reciever Functions
// Get Investor details by Mobile Numbers
func (s *investorService) GetByMobileNumber(
	ctx context.Context,
	mobileNumber string,
) (*data.Investor, error) {

	query := `
		SELECT 
			id,
			mobile_number,
			investor_type,
			mobile_verified_at,
			kyc_status,
			created_at,
			updated_at
		FROM investors
		WHERE mobile_number = $1
	`

	var investor data.Investor

	err := s.db.QueryRow(ctx, query, mobileNumber).Scan(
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
			return nil, pgx.ErrNoRows
		}

		return nil, fmt.Errorf("Failed to get investor by mobile number : %w", err)
	}

	return &investor, nil
}

// Get Investor details using ID - Primary Key
func (s *investorService) GetByID(
	ctx context.Context,
	investorID int64,
) (*data.Investor, error) {

	query := `
		SELECT
			id,
			mobile_number,
			investor_type,
			mobile_verified_at,
			kyc_status,
			created_at,
			updated_at
		FROM investors
		WHERE id = $1
	`

	var investor data.Investor

	err := s.db.QueryRow(ctx, query, investorID).Scan(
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
			return nil, pgx.ErrNoRows
		}

		return nil, fmt.Errorf("failed to get investor by ID: %w", err)
	}

	return &investor, nil
}

// creates an investor after successful mobile OTP verification.
func (s *investorService) CreateInvestor(
	ctx context.Context,
	mobileNumber string,
	investorType string,
) (*data.Investor, error) {

	query := `
		INSERT INTO investors (
			mobile_number,
			investor_type,
			mobile_verified_at
		)
		VALUES ($1, $2, NOW())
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

	err := s.db.QueryRow(
		ctx,
		query,
		mobileNumber,
		investorType,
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
		return nil, fmt.Errorf("failed to create investor: %w", err)
	}

	return &investor, nil
}
