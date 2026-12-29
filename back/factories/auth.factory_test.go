package factories

import (
	"context"
	"errors"
	"testing"
	"time"

	"back/data"
	"back/helpers"
	"back/services"

	"github.com/jackc/pgx/v5"
)

// --------------------------------------------------
// Fake Investor Service
// --------------------------------------------------

type fakeInvestorService struct {
	investor *data.Investor
	getErr   error
}

func (f *fakeInvestorService) GetByMobileNumber(
	ctx context.Context,
	mobileNumber string,
) (*data.Investor, error) {
	return f.investor, f.getErr
}

func (f *fakeInvestorService) GetByID(
	ctx context.Context,
	investorID int64,
) (*data.Investor, error) {
	return nil, nil
}

func (f *fakeInvestorService) CreateInvestor(
	ctx context.Context,
	mobileNumber string,
	investorType string,
) (*data.Investor, error) {
	return nil, nil
}

// --------------------------------------------------
// Fake OTP Service
// --------------------------------------------------

type fakeOTPService struct {
	latestChallenge *data.OTPChallenge
	latestErr       error
	createErr       error

	markVerifiedErr error
	incrementErr    error
	incrementResult bool

	createCalls    int
	incrementCalls int
	verifyCalls    int

	createdHash []byte
	createdOTP  *data.OTPChallenge

	verifiedTokenHash   []byte
	verifiedTokenExpiry time.Time

	markLoginVerifiedCalls       int
	markLoginVerifiedChallengeID int64
	markLoginVerifiedErr         error
}

func (f *fakeOTPService) CreateChallenge(
	ctx context.Context,
	mobileNumber string,
	investorType *string,
	purpose string,
	otpHash []byte,
	expiresAt time.Time,
	resendCooldown time.Duration,
) (*data.OTPChallenge, error) {

	f.createCalls++
	f.createdHash = otpHash

	if f.createErr != nil {
		return nil, f.createErr
	}

	f.createdOTP = &data.OTPChallenge{
		MobileNumber: mobileNumber,
		CreatedAt:    time.Now(),
	}

	return f.createdOTP, nil
}

func (f *fakeOTPService) GetLatestChallenge(
	ctx context.Context,
	mobileNumber string,
	purpose string,
) (*data.OTPChallenge, error) {
	return f.latestChallenge, f.latestErr
}

func (f *fakeOTPService) IncrementAttempts(
	ctx context.Context,
	challengeID int64,
	maxAttempts int,
) (bool, error) {
	f.incrementCalls++

	if f.incrementErr != nil {
		return false, f.incrementErr
	}

	return f.incrementResult, nil
}

func (f *fakeOTPService) MarkOTPVerified(
	ctx context.Context,
	challengeID int64,
	tokenHash []byte,
	tokenExpiresAt time.Time,
) error {
	f.verifyCalls++

	if f.markVerifiedErr != nil {
		return f.markVerifiedErr
	}

	f.verifiedTokenHash = tokenHash
	f.verifiedTokenExpiry = tokenExpiresAt

	return nil
}

func (f *fakeOTPService) MarkLoginOTPVerified(
	ctx context.Context,
	challengeID int64,
) error {
	f.markLoginVerifiedCalls++
	f.markLoginVerifiedChallengeID = challengeID
	return f.markLoginVerifiedErr
}

// --------------------------------------------------
// Fake Signup Service
// --------------------------------------------------

type fakeSignupService struct {
	investor  *data.Investor
	err       error
	calls     int
	tokenHash []byte
}

func (f *fakeSignupService) CompleteSignup(
	ctx context.Context,
	tokenHash []byte,
) (*data.Investor, error) {
	f.calls++
	f.tokenHash = tokenHash
	return f.investor, f.err
}

// --------------------------------------------------
// Test Factory Setup
// --------------------------------------------------

func newTestAuthFactory(
	investorService *fakeInvestorService,
	otpService *fakeOTPService,
	exposeOTP bool,
) *AuthFactory {

	return NewAuthFactory(
		investorService,
		otpService,
		&fakeSignupService{},
		AuthFactoryConfig{
			DefaultPhoneRegion:      "IN",
			OTPExpiry:               5 * time.Minute,
			OTPResendCooldown:       30 * time.Second,
			OTPMaxAttempts:          5,
			VerificationTokenExpiry: 10 * time.Minute,
			OTPHashSecret:           "test-secret",
			ExposeOTPInResponse:     exposeOTP,
			JWTSecret:               "test-jwt-secret",
			JWTExpiry:               time.Hour,
		},
	)
}

// --------------------------------------------------
// Tests
// --------------------------------------------------

func TestSendSignupMobileOTP_Success(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: pgx.ErrNoRows,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	response, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INDIVIDUAL",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if response == nil {
		t.Fatal("expected response, got nil")
	}

	if response.MobileNumber != "+919876543210" {
		t.Errorf(
			"expected normalized mobile number +919876543210, got %s",
			response.MobileNumber,
		)
	}

	if response.OTP == "" {
		t.Error("expected OTP to be included in response")
	}

	if len(response.OTP) != 6 {
		t.Errorf("expected 6-digit OTP, got %s", response.OTP)
	}

	if response.ExpiresIn != 300 {
		t.Errorf("expected expiry 300 seconds, got %d", response.ExpiresIn)
	}

	if response.ResendAfterSeconds != 30 {
		t.Errorf(
			"expected resend cooldown 30 seconds, got %d",
			response.ResendAfterSeconds,
		)
	}

	if otpService.createCalls != 1 {
		t.Errorf(
			"expected CreateChallenge to be called once, got %d",
			otpService.createCalls,
		)
	}

	// Verify that the OTP returned to the caller matches the stored hash.
	valid, err := helpers.VerifyOTP(
		response.OTP,
		otpService.createdHash,
		"test-secret",
	)

	if err != nil {
		t.Fatalf("failed to verify generated OTP: %v", err)
	}

	if !valid {
		t.Error("returned OTP does not match the stored OTP hash")
	}
}

func TestSendSignupMobileOTP_OTPNotExposed(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: pgx.ErrNoRows,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
	}

	factory := newTestAuthFactory(investorService, otpService, false)

	response, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INDIVIDUAL",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if response.OTP != "" {
		t.Error("expected OTP to be omitted from response")
	}

	if otpService.createCalls != 1 {
		t.Errorf("expected one challenge creation, got %d", otpService.createCalls)
	}
}

func TestSendSignupMobileOTP_InvalidMobile(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: pgx.ErrNoRows,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	_, err := factory.SendSignupMobileOTP(
		context.Background(),
		"123",
		"INDIVIDUAL",
	)

	if err == nil {
		t.Fatal("expected error for invalid mobile number")
	}

	if otpService.createCalls != 0 {
		t.Error("CreateChallenge should not be called for invalid mobile")
	}
}

func TestSendSignupMobileOTP_InvalidInvestorType(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: pgx.ErrNoRows,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	_, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INVALID_TYPE",
	)

	if err == nil {
		t.Fatal("expected error for invalid investor type")
	}

	if otpService.createCalls != 0 {
		t.Error("CreateChallenge should not be called for invalid investor type")
	}
}

func TestSendSignupMobileOTP_InvestorAlreadyRegistered(t *testing.T) {
	investorService := &fakeInvestorService{
		investor: &data.Investor{},
		getErr:   nil,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	_, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INDIVIDUAL",
	)

	if !errors.Is(err, ErrInvestorAlreadyRegistered) {
		t.Fatalf(
			"expected ErrInvestorAlreadyRegistered, got: %v",
			err,
		)
	}

	if otpService.createCalls != 0 {
		t.Error("CreateChallenge should not be called for existing investor")
	}
}

func TestSendSignupMobileOTP_InvestorLookupError(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: errors.New("database connection failed"),
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	_, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INDIVIDUAL",
	)

	if err == nil {
		t.Fatal("expected database lookup error")
	}

	if otpService.createCalls != 0 {
		t.Error("CreateChallenge should not be called after lookup failure")
	}
}

func TestSendSignupMobileOTP_ResendCooldown(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: pgx.ErrNoRows,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
		createErr: services.ErrOTPResendCooldown,
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	_, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INDIVIDUAL",
	)

	if !errors.Is(err, services.ErrOTPResendCooldown) {
		t.Fatalf(
			"expected ErrOTPResendCooldown, got: %v",
			err,
		)
	}

	if otpService.createCalls != 1 {
		t.Errorf(
			"expected CreateChallenge to be called once, got %d",
			otpService.createCalls,
		)
	}
}

func TestSendSignupMobileOTP_CreateChallengeError(t *testing.T) {
	investorService := &fakeInvestorService{
		getErr: pgx.ErrNoRows,
	}

	otpService := &fakeOTPService{
		latestErr: services.ErrOTPChallengeNotFound,
		createErr: errors.New("failed to insert challenge"),
	}

	factory := newTestAuthFactory(investorService, otpService, true)

	_, err := factory.SendSignupMobileOTP(
		context.Background(),
		"9876543210",
		"INDIVIDUAL",
	)

	if err == nil {
		t.Fatal("expected challenge creation error")
	}

	if otpService.createCalls != 1 {
		t.Errorf("expected one CreateChallenge call, got %d", otpService.createCalls)
	}
}

func TestCompleteSignup_GeneratesJWT(t *testing.T) {
	investor := &data.Investor{
		ID:           42,
		MobileNumber: "+919876543210",
		InvestorType: helpers.InvestorTypeIndividual,
		KYCStatus:    string(data.KYCStatusNotStarted),
	}
	signupService := &fakeSignupService{investor: investor}
	factory := newTestAuthFactory(
		&fakeInvestorService{},
		&fakeOTPService{},
		false,
	)
	factory.signupService = signupService

	response, err := factory.CompleteSignup(
		context.Background(),
		"signup-verification-token",
	)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if response == nil {
		t.Fatal("expected response, got nil")
	}

	if response.AccessToken == "" {
		t.Fatal("expected access token in response")
	}
	if response.TokenType != "Bearer" {
		t.Errorf("expected token type Bearer, got %q", response.TokenType)
	}
	if response.ExpiresIn != int(time.Hour.Seconds()) {
		t.Errorf("expected expiry %d seconds, got %d", int(time.Hour.Seconds()), response.ExpiresIn)
	}
	if response.InvestorID != investor.ID ||
		response.MobileNumber != investor.MobileNumber ||
		response.InvestorType != investor.InvestorType ||
		response.KYCStatus != investor.KYCStatus {
		t.Errorf("response investor details do not match signup result: %+v", response)
	}

	claims, err := helpers.ValidateJWT(response.AccessToken, factory.config.JWTSecret)
	if err != nil {
		t.Fatalf("expected a valid JWT, got validation error: %v", err)
	}
	if claims.Subject != "42" {
		t.Errorf("expected JWT subject 42, got %q", claims.Subject)
	}
	if claims.InvestorType != investor.InvestorType {
		t.Errorf("expected JWT investor type %q, got %q", investor.InvestorType, claims.InvestorType)
	}

	expectedTokenHash, err := helpers.HashVerificationToken("signup-verification-token")
	if err != nil {
		t.Fatalf("failed to hash expected verification token: %v", err)
	}
	if string(signupService.tokenHash) != string(expectedTokenHash) {
		t.Error("signup service did not receive the hashed verification token")
	}
	if signupService.calls != 1 {
		t.Errorf("expected signup service to be called once, got %d", signupService.calls)
	}
}

func TestCompleteSignup_JWTGenerationError(t *testing.T) {
	signupService := &fakeSignupService{
		investor: &data.Investor{
			ID:           42,
			InvestorType: helpers.InvestorTypeIndividual,
		},
	}
	factory := newTestAuthFactory(
		&fakeInvestorService{},
		&fakeOTPService{},
		false,
	)
	factory.signupService = signupService
	factory.config.JWTSecret = ""

	response, err := factory.CompleteSignup(context.Background(), "signup-token")
	if err == nil {
		t.Fatal("expected JWT generation error")
	}
	if response != nil {
		t.Errorf("expected no response when JWT generation fails, got %+v", response)
	}
	if signupService.calls != 1 {
		t.Errorf("expected signup service to be called once, got %d", signupService.calls)
	}
}

func TestVerifyLoginMobileOTP_GeneratesJWT(t *testing.T) {
	investor := &data.Investor{
		ID:           73,
		MobileNumber: "+919876543210",
		InvestorType: helpers.InvestorTypeCorporate,
		KYCStatus:    string(data.KYCStatusInProgress),
	}
	otpHash, err := helpers.HashOTP("123456", "test-secret")
	if err != nil {
		t.Fatalf("failed to hash test OTP: %v", err)
	}
	otpService := &fakeOTPService{
		latestChallenge: &data.OTPChallenge{
			ID:        9,
			OTPHash:   otpHash,
			ExpiresAt: time.Now().Add(time.Minute),
		},
	}
	factory := newTestAuthFactory(
		&fakeInvestorService{investor: investor},
		otpService,
		false,
	)

	response, err := factory.VerifyLoginMobileOTP(
		context.Background(),
		"9876543210",
		"123456",
	)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if response == nil {
		t.Fatal("expected response, got nil")
	}

	if !response.Authenticated {
		t.Error("expected authenticated response")
	}
	if response.AccessToken == "" {
		t.Fatal("expected access token in response")
	}
	if response.TokenType != "Bearer" {
		t.Errorf("expected token type Bearer, got %q", response.TokenType)
	}
	if response.ExpiresIn != int(time.Hour.Seconds()) {
		t.Errorf("expected expiry %d seconds, got %d", int(time.Hour.Seconds()), response.ExpiresIn)
	}
	if response.InvestorID != investor.ID ||
		response.MobileNumber != investor.MobileNumber ||
		response.InvestorType != investor.InvestorType ||
		response.KYCStatus != investor.KYCStatus {
		t.Errorf("response investor details do not match login result: %+v", response)
	}

	claims, err := helpers.ValidateJWT(response.AccessToken, factory.config.JWTSecret)
	if err != nil {
		t.Fatalf("expected a valid JWT, got validation error: %v", err)
	}
	if claims.Subject != "73" {
		t.Errorf("expected JWT subject 73, got %q", claims.Subject)
	}
	if claims.InvestorType != investor.InvestorType {
		t.Errorf("expected JWT investor type %q, got %q", investor.InvestorType, claims.InvestorType)
	}
	if otpService.markLoginVerifiedCalls != 1 {
		t.Errorf("expected OTP to be marked verified once, got %d", otpService.markLoginVerifiedCalls)
	}
	if otpService.markLoginVerifiedChallengeID != 9 {
		t.Errorf("expected challenge 9 to be marked verified, got %d", otpService.markLoginVerifiedChallengeID)
	}
}

func TestVerifyLoginMobileOTP_JWTGenerationError(t *testing.T) {
	otpHash, err := helpers.HashOTP("123456", "test-secret")
	if err != nil {
		t.Fatalf("failed to hash test OTP: %v", err)
	}
	otpService := &fakeOTPService{
		latestChallenge: &data.OTPChallenge{
			ID:        9,
			OTPHash:   otpHash,
			ExpiresAt: time.Now().Add(time.Minute),
		},
	}
	factory := newTestAuthFactory(
		&fakeInvestorService{
			investor: &data.Investor{
				ID:           73,
				MobileNumber: "+919876543210",
				InvestorType: helpers.InvestorTypeIndividual,
			},
		},
		otpService,
		false,
	)
	factory.config.JWTSecret = ""

	response, err := factory.VerifyLoginMobileOTP(
		context.Background(),
		"9876543210",
		"123456",
	)
	if err == nil {
		t.Fatal("expected JWT generation error")
	}
	if response != nil {
		t.Errorf("expected no response when JWT generation fails, got %+v", response)
	}
	if otpService.markLoginVerifiedCalls != 1 {
		t.Errorf("expected valid OTP to be marked verified once, got %d", otpService.markLoginVerifiedCalls)
	}
}
