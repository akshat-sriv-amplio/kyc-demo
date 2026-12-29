package services

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type testEnvironment struct {
	pool       *pgxpool.Pool
	adminPool  *pgxpool.Pool
	schemaName string
}

func setupSignupTestDB(t *testing.T) *testEnvironment {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")

	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL environment variable is required")
	}

	ctx := context.Background()

	adminPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	schemaName := fmt.Sprintf("signup_test_%d", time.Now().UnixNano())

	_, err = adminPool.Exec(
		ctx,
		fmt.Sprintf("CREATE SCHEMA %s", schemaName),
	)
	if err != nil {
		adminPool.Close()
		t.Fatalf("failed to create test schema: %v", err)
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		adminPool.Exec(ctx, fmt.Sprintf("DROP SCHEMA %s CASCADE", schemaName))
		adminPool.Close()
		t.Fatalf("failed to parse database configuration: %v", err)
	}

	config.ConnConfig.RuntimeParams["search_path"] = schemaName

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		adminPool.Exec(ctx, fmt.Sprintf("DROP SCHEMA %s CASCADE", schemaName))
		adminPool.Close()
		t.Fatalf("failed to create test connection pool: %v", err)
	}

	env := &testEnvironment{
		pool:       pool,
		adminPool:  adminPool,
		schemaName: schemaName,
	}

	createTestTables(t, pool)

	t.Cleanup(func() {
		pool.Close()

		_, err := adminPool.Exec(
			context.Background(),
			fmt.Sprintf("DROP SCHEMA %s CASCADE", schemaName),
		)
		if err != nil {
			t.Errorf("failed to drop test schema: %v", err)
		}

		adminPool.Close()
	})

	return env
}

func createTestTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()

	queries := []string{
		`
		CREATE TABLE investors (
			id BIGSERIAL PRIMARY KEY,
			mobile_number VARCHAR(16) NOT NULL UNIQUE,
			investor_type VARCHAR(30) NOT NULL,
			mobile_verified_at TIMESTAMPTZ NOT NULL,
			kyc_status VARCHAR(30) NOT NULL DEFAULT 'NOT_STARTED',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
		`,
		`
		CREATE TABLE otp_challenges (
			id BIGSERIAL PRIMARY KEY,
			mobile_number VARCHAR(16) NOT NULL,
			investor_type VARCHAR(30),
			purpose VARCHAR(20) NOT NULL,
			otp_hash BYTEA NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			attempts INTEGER NOT NULL DEFAULT 0,
			consumed_at TIMESTAMPTZ,
			verified_at TIMESTAMPTZ,
			verification_token_hash BYTEA,
			verification_token_expires_at TIMESTAMPTZ,
			verification_token_consumed_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
		`,
	}

	for _, query := range queries {
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatalf("failed to create test table: %v", err)
		}
	}
}

func createTestTokenHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

func insertTestChallenge(
	t *testing.T,
	pool *pgxpool.Pool,
	mobileNumber string,
	tokenHash []byte,
	expired bool,
	verified bool,
	consumed bool,
) int64 {
	t.Helper()

	ctx := context.Background()

	var verifiedAt interface{}
	if verified {
		verifiedAt = time.Now()
	}

	var consumedAt interface{}
	if consumed {
		consumedAt = time.Now()
	}

	expiresAt := time.Now().Add(10 * time.Minute)
	if expired {
		expiresAt = time.Now().Add(-10 * time.Minute)
	}

	var challengeID int64

	err := pool.QueryRow(
		ctx,
		`
		INSERT INTO otp_challenges (
			mobile_number,
			investor_type,
			purpose,
			otp_hash,
			expires_at,
			consumed_at,
			verified_at,
			verification_token_hash,
			verification_token_expires_at
		)
		VALUES ($1, $2, 'SIGNUP', $3, $4, NOW(), $5, $6, $7)
		RETURNING id
		`,
		mobileNumber,
		"INDIVIDUAL",
		[]byte("test-otp-hash"),
		time.Now().Add(10*time.Minute),
		verifiedAt,
		tokenHash,
		expiresAt,
	).Scan(&challengeID)

	if err != nil {
		t.Fatalf("failed to insert test challenge: %v", err)
	}

	// Set token consumption independently from OTP consumption.
	_, err = pool.Exec(
		ctx,
		`
		UPDATE otp_challenges
		SET verification_token_consumed_at = $2
		WHERE id = $1
		`,
		challengeID,
		consumedAt,
	)
	if err != nil {
		t.Fatalf("failed to set token consumption: %v", err)
	}

	return challengeID
}

func TestCompleteSignup_ValidToken(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	tokenHash := createTestTokenHash("valid-token")

	insertTestChallenge(
		t,
		env.pool,
		"+919876543210",
		tokenHash,
		false,
		true,
		false,
	)

	investor, err := service.CompleteSignup(
		context.Background(),
		tokenHash,
	)

	if err != nil {
		t.Fatalf("expected successful signup, got: %v", err)
	}

	if investor.MobileNumber != "+919876543210" {
		t.Errorf("unexpected mobile number: %s", investor.MobileNumber)
	}

	if investor.InvestorType != "INDIVIDUAL" {
		t.Errorf("unexpected investor type: %s", investor.InvestorType)
	}

	if investor.KYCStatus != "NOT_STARTED" {
		t.Errorf("unexpected KYC status: %s", investor.KYCStatus)
	}
}

func TestCompleteSignup_InvalidToken(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	_, err := service.CompleteSignup(
		context.Background(),
		createTestTokenHash("unknown-token"),
	)

	if err != ErrInvalidSignupToken {
		t.Fatalf("expected ErrInvalidSignupToken, got: %v", err)
	}
}

func TestCompleteSignup_ExpiredToken(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	tokenHash := createTestTokenHash("expired-token")

	insertTestChallenge(
		t,
		env.pool,
		"+919876543211",
		tokenHash,
		true,
		true,
		false,
	)

	_, err := service.CompleteSignup(context.Background(), tokenHash)

	if err != ErrExpiredSignupToken {
		t.Fatalf("expected ErrExpiredSignupToken, got: %v", err)
	}
}

func TestCompleteSignup_ConsumedToken(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	tokenHash := createTestTokenHash("consumed-token")

	insertTestChallenge(
		t,
		env.pool,
		"+919876543212",
		tokenHash,
		false,
		true,
		true,
	)

	_, err := service.CompleteSignup(context.Background(), tokenHash)

	if err != ErrUsedSignupToken {
		t.Fatalf("expected ErrUsedSignupToken, got: %v", err)
	}
}

func TestCompleteSignup_UnverifiedOTP(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	tokenHash := createTestTokenHash("unverified-token")

	insertTestChallenge(
		t,
		env.pool,
		"+919876543213",
		tokenHash,
		false,
		false,
		false,
	)

	_, err := service.CompleteSignup(context.Background(), tokenHash)

	if err != ErrInvalidChallenge {
		t.Fatalf("expected ErrInvalidChallenge, got: %v", err)
	}
}

func TestCompleteSignup_DuplicateMobileRollback(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	ctx := context.Background()
	mobileNumber := "+919876543214"
	tokenHash := createTestTokenHash("duplicate-token")

	// Insert an investor with the same mobile number first.
	_, err := env.pool.Exec(
		ctx,
		`
		INSERT INTO investors (
			mobile_number,
			investor_type,
			mobile_verified_at
		)
		VALUES ($1, 'INDIVIDUAL', NOW())
		`,
		mobileNumber,
	)
	if err != nil {
		t.Fatalf("failed to insert existing investor: %v", err)
	}

	challengeID := insertTestChallenge(
		t,
		env.pool,
		mobileNumber,
		tokenHash,
		false,
		true,
		false,
	)

	_, err = service.CompleteSignup(ctx, tokenHash)

	if err != ErrInvestorExists {
		t.Fatalf("expected ErrInvestorExists, got: %v", err)
	}

	// Verify that token consumption was rolled back.
	var tokenConsumedAt *time.Time

	err = env.pool.QueryRow(
		ctx,
		`
		SELECT verification_token_consumed_at
		FROM otp_challenges
		WHERE id = $1
		`,
		challengeID,
	).Scan(&tokenConsumedAt)

	if err != nil {
		t.Fatalf("failed to check token consumption: %v", err)
	}

	if tokenConsumedAt != nil {
		t.Fatal("expected token consumption to be rolled back")
	}
}

func TestCompleteSignup_ConcurrentRequests(t *testing.T) {
	env := setupSignupTestDB(t)
	service := NewSignupService(env.pool)

	tokenHash := createTestTokenHash("concurrent-token")

	insertTestChallenge(
		t,
		env.pool,
		"+919876543215",
		tokenHash,
		false,
		true,
		false,
	)

	const requestCount = 2

	var wg sync.WaitGroup
	var mu sync.Mutex

	successCount := 0
	errorCount := 0

	for i := 0; i < requestCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, err := service.CompleteSignup(
				context.Background(),
				tokenHash,
			)

			mu.Lock()
			defer mu.Unlock()

			if err == nil {
				successCount++
			} else {
				errorCount++
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected exactly one success, got %d", successCount)
	}

	if errorCount != 1 {
		t.Errorf("expected exactly one failure, got %d", errorCount)
	}

	var investorCount int

	err := env.pool.QueryRow(
		context.Background(),
		`
		SELECT COUNT(*)
		FROM investors
		WHERE mobile_number = $1
		`,
		"+919876543215",
	).Scan(&investorCount)

	if err != nil {
		t.Fatalf("failed to count investors: %v", err)
	}

	if investorCount != 1 {
		t.Errorf("expected exactly one investor, got %d", investorCount)
	}
}
