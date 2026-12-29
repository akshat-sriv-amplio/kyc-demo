package factories

import (
	"back/dtos/responses"
	"back/helpers"
	"back/services"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type AuthFactory struct {
	investorService services.InvestorService
	otpService      services.OTPService
	signupService   services.SignupService
	// smsService      SMSService
	config AuthFactoryConfig
}

type AuthFactoryConfig struct {
	DefaultPhoneRegion      string
	OTPExpiry               time.Duration
	OTPResendCooldown       time.Duration
	OTPMaxAttempts          int
	VerificationTokenExpiry time.Duration
	OTPHashSecret           string
	ExposeOTPInResponse     bool
	JWTSecret               string
	JWTExpiry               time.Duration
}

func NewAuthFactory(
	investorService services.InvestorService,
	otpService services.OTPService,
	signupService services.SignupService,
	config AuthFactoryConfig,
) *AuthFactory {
	return &AuthFactory{
		investorService: investorService,
		otpService:      otpService,
		signupService:   signupService,
		config:          config,
	}
}

var (
	ErrInvestorAlreadyRegistered = errors.New(
		"Mobile Number is already Registered, Please Login ",
	)

	ErrOTPResendCooldown = errors.New(
		"Please Wait before requesting another OTP",
	)

	ErrInvalidOTP          = errors.New("invalid OTP")
	ErrOTPExpired          = errors.New("OTP has expired")
	ErrOTPAlreadyUsed      = errors.New("OTP has already been used")
	ErrOTPAttemptsExceeded = errors.New("maximum OTP attempts reached")

	ErrInvestorNotFound = errors.New("Investor is not registered , please sign up")
	ErrLoginOTPNotFound = errors.New("Login OTP challenge not found")
)

// For Signup
func (a *AuthFactory) SendSignupMobileOTP(
	ctx context.Context,
	mobileNumber string,
	investorType string,
) (*responses.SendSignupOTPData, error) {

	// 1. Normalize and validate mobile number.
	normalizedMobile, err := helpers.NormalizeMobileNumber(
		mobileNumber,
		a.config.DefaultPhoneRegion,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid mobile number: %w", err)
	}

	// 2. Normalize and validate investor type.
	normalizedInvestorType, err := helpers.NormalizeInvestorType(investorType)
	if err != nil {
		return nil, fmt.Errorf("invalid investor type: %w", err)
	}

	// 3. Check whether investor already exists.
	_, err = a.investorService.GetByMobileNumber(
		ctx,
		normalizedMobile,
	)

	if err == nil {
		return nil, ErrInvestorAlreadyRegistered
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to check existing investor: %w", err)
	}

	// 4. Check OTP resend cooldown.
	// latestChallenge, err := a.otpService.GetLatestChallenge(
	// 	ctx,
	// 	normalizedMobile,
	// 	services.OTPPurposeSignup,
	// )

	// if err == nil {
	// 	elapsed := time.Since(latestChallenge.CreatedAt)

	// 	if elapsed < a.config.OTPResendCooldown {
	// 		remaining := a.config.OTPResendCooldown - elapsed

	// 		return nil, fmt.Errorf(
	// 			"%w: retry after %d seconds",
	// 			ErrOTPResendCooldown,
	// 			int(remaining.Seconds())+1,
	// 		)
	// 	}
	// } else if !errors.Is(err, services.ErrOTPChallengeNotFound) {
	// 	return nil, fmt.Errorf("failed to check latest OTP challenge: %w", err)
	// }

	// 5. Generate OTP.
	otp, err := helpers.GenerateRandomOTP()
	if err != nil {
		return nil, fmt.Errorf("failed to generate OTP: %w", err)
	}

	// 6. Hash OTP.
	otpHash, err := helpers.HashOTP(
		otp,
		a.config.OTPHashSecret,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to hash OTP: %w", err)
	}

	// 7. Calculate OTP expiry.
	expiresAt := time.Now().Add(a.config.OTPExpiry)

	// 8. Create OTP challenge.
	challenge, err := a.otpService.CreateChallenge(
		ctx,
		normalizedMobile,
		&normalizedInvestorType,
		services.OTPPurposeSignup,
		otpHash,
		expiresAt,
		a.config.OTPResendCooldown,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create OTP challenge: %w", err)
	}

	// 10. Return response.
	response := &responses.SendSignupOTPData{
		MobileNumber:       challenge.MobileNumber,
		ExpiresIn:          int(a.config.OTPExpiry.Seconds()),
		ResendAfterSeconds: int(a.config.OTPResendCooldown.Seconds()),
	}
	if a.config.ExposeOTPInResponse {
		response.OTP = otp
	}

	return response, nil
}

func (a *AuthFactory) VerifySignupMobileOTP(
	ctx context.Context,
	mobileNumber string,
	submittedOTP string,
) (*responses.VerifyMobileOTPData, error) {

	// 1. Normalize mobile number.
	normalizedMobile, err := helpers.NormalizeMobileNumber(
		mobileNumber,
		a.config.DefaultPhoneRegion,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid mobile number: %w", err)
	}

	// 2. Retrieve latest signup OTP challenge.
	challenge, err := a.otpService.GetLatestChallenge(
		ctx,
		normalizedMobile,
		services.OTPPurposeSignup,
	)

	if err != nil {
		if errors.Is(err, services.ErrOTPChallengeNotFound) {
			return nil, services.ErrOTPChallengeNotFound
		}

		return nil, fmt.Errorf("failed to retrieve OTP challenge: %w", err)
	}

	// 3. Check whether OTP has already been consumed.
	if challenge.ConsumedAt != nil {
		return nil, ErrOTPAlreadyUsed
	}

	// 4. Check OTP expiry.
	if time.Now().After(challenge.ExpiresAt) {
		return nil, ErrOTPExpired
	}

	// 5. Check maximum attempts.
	if challenge.Attempts >= a.config.OTPMaxAttempts {
		return nil, ErrOTPAttemptsExceeded
	}

	// 6. Verify submitted OTP.
	valid, err := helpers.VerifyOTP(
		submittedOTP,
		challenge.OTPHash,
		a.config.OTPHashSecret,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to verify OTP: %w", err)
	}

	if !valid {
		_, err := a.otpService.IncrementAttempts(
			ctx,
			challenge.ID,
			a.config.OTPMaxAttempts,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to increment OTP attempts: %w", err)
		}

		return nil, ErrInvalidOTP
	}

	// 7. Generate signup verification token.
	verificationToken, err := helpers.GenerateVerificationToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate verification token: %w", err)
	}

	// 8. Hash verification token before storing it.
	tokenHash, err := helpers.HashVerificationToken(verificationToken)
	if err != nil {
		return nil, fmt.Errorf("failed to hash verification token: %w", err)
	}

	// 9. Calculate verification token expiry.
	tokenExpiresAt := time.Now().Add(a.config.VerificationTokenExpiry)

	// 10. Mark OTP as verified and consume it.
	err = a.otpService.MarkOTPVerified(
		ctx,
		challenge.ID,
		tokenHash,
		tokenExpiresAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to mark OTP as verified: %w", err)
	}

	// 11. Return verification token to frontend.
	return &responses.VerifyMobileOTPData{
		Verified:                true,
		SignupVerificationToken: verificationToken,
	}, nil
}

func (a *AuthFactory) CompleteSignup(
	ctx context.Context,
	signupVerificationToken string,
) (*responses.CompleteSignUpData, error) {

	// 1. Validate that token is provided.
	if signupVerificationToken == "" {
		return nil, errors.New("signup verification token is required")
	}

	// 2. Hash the verification token.
	tokenHash, err := helpers.HashVerificationToken(
		signupVerificationToken,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to hash signup verification token: %w",
			err,
		)
	}

	// 3. Complete signup through SignupService.
	investor, err := a.signupService.CompleteSignup(
		ctx,
		tokenHash,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to complete signup: %w", err)
	}

	// 4. Adding JWT generation
	accessToken, err := helpers.GenerateJWT(
		investor.ID,
		investor.InvestorType,
		a.config.JWTSecret,
		a.config.JWTExpiry,
	)

	if err != nil {
		return nil, fmt.Errorf("Failed to generate Access Token : %w", err)
	}

	// 5. Prepare response.
	return &responses.CompleteSignUpData{
		InvestorID:   investor.ID,
		MobileNumber: investor.MobileNumber,
		InvestorType: investor.InvestorType,
		KYCStatus:    investor.KYCStatus,
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(a.config.JWTExpiry.Seconds()),
	}, nil
}

// For Login

func (a *AuthFactory) SendLoginMobileOTP(
	ctx context.Context,
	mobileNumber string,
) (*responses.SendLoginOTPData, error) {

	// 1. Normalize and validate mobile number.
	normalizedMobile, err := helpers.NormalizeMobileNumber(
		mobileNumber,
		a.config.DefaultPhoneRegion,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid mobile number: %w", err)
	}

	// 2. Check whether investor exists.
	_, err = a.investorService.GetByMobileNumber(
		ctx,
		normalizedMobile,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvestorNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to check existing investor: %w", err)
	}

	// 3. Generate OTP.
	otp, err := helpers.GenerateRandomOTP()
	if err != nil {
		return nil, fmt.Errorf("failed to generate OTP: %w", err)
	}

	// 4. Hash OTP.
	otpHash, err := helpers.HashOTP(
		otp,
		a.config.OTPHashSecret,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to hash OTP: %w", err)
	}

	// 5. Calculate expiry.
	expiresAt := time.Now().Add(a.config.OTPExpiry)

	// 6. Create LOGIN OTP challenge.
	challenge, err := a.otpService.CreateChallenge(
		ctx,
		normalizedMobile,
		nil,
		services.OTPPurposeLogin,
		otpHash,
		expiresAt,
		a.config.OTPResendCooldown,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create login OTP challenge: %w", err)
	}

	// 7. Prepare response.
	response := &responses.SendLoginOTPData{
		MobileNumber:       challenge.MobileNumber,
		ExpiresIn:          int(a.config.OTPExpiry.Seconds()),
		ResendAfterSeconds: int(a.config.OTPResendCooldown.Seconds()),
	}

	if a.config.ExposeOTPInResponse {
		response.OTP = otp
	}

	return response, nil
}

func (a *AuthFactory) VerifyLoginMobileOTP(
	ctx context.Context,
	mobileNumber string,
	submittedOTP string,
) (*responses.VerifyLoginOTPData, error) {

	// 1. Normalize mobile number.
	normalizedMobile, err := helpers.NormalizeMobileNumber(
		mobileNumber,
		a.config.DefaultPhoneRegion,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid mobile number: %w", err)
	}

	// 2. Retrieve latest LOGIN OTP challenge.
	challenge, err := a.otpService.GetLatestChallenge(
		ctx,
		normalizedMobile,
		services.OTPPurposeLogin,
	)

	if err != nil {
		if errors.Is(err, services.ErrOTPChallengeNotFound) {
			return nil, ErrLoginOTPNotFound
		}

		return nil, fmt.Errorf("failed to retrieve login OTP challenge: %w", err)
	}

	// 3. Check whether OTP is already consumed.
	if challenge.ConsumedAt != nil {
		return nil, ErrOTPAlreadyUsed
	}

	// 4. Check OTP expiry.
	if time.Now().After(challenge.ExpiresAt) {
		return nil, ErrOTPExpired
	}

	// 5. Check maximum attempts.
	if challenge.Attempts >= a.config.OTPMaxAttempts {
		return nil, ErrOTPAttemptsExceeded
	}

	// 6. Verify submitted OTP.
	valid, err := helpers.VerifyOTP(
		submittedOTP,
		challenge.OTPHash,
		a.config.OTPHashSecret,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to verify login OTP: %w", err)
	}

	if !valid {
		updated, err := a.otpService.IncrementAttempts(
			ctx,
			challenge.ID,
			a.config.OTPMaxAttempts,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to increment login OTP attempts: %w", err)
		}

		if !updated {
			return nil, ErrOTPAttemptsExceeded
		}

		return nil, ErrInvalidOTP
	}

	// 7. Retrieve investor details.
	investor, err := a.investorService.GetByMobileNumber(
		ctx,
		normalizedMobile,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvestorNotFound
		}

		return nil, fmt.Errorf("failed to retrieve investor: %w", err)
	}

	// 8. Atomically consume and verify LOGIN OTP.
	err = a.otpService.MarkLoginOTPVerified(
		ctx,
		challenge.ID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to mark login OTP as verified: %w", err)
	}

	// 9.Generate JWT after Successful OTP Verification.

	accessToken, err := helpers.GenerateJWT(
		investor.ID,
		investor.InvestorType,
		a.config.JWTSecret,
		a.config.JWTExpiry,
	)

	if err != nil {
		return nil, fmt.Errorf("Failed to generate access token : %w", err)
	}

	// 10. Return authenticated investor information.
	return &responses.VerifyLoginOTPData{
		Authenticated: true,
		InvestorID:    investor.ID,
		MobileNumber:  investor.MobileNumber,
		InvestorType:  investor.InvestorType,
		KYCStatus:     investor.KYCStatus,
		AccessToken:   accessToken,
		TokenType:     "Bearer",
		ExpiresIn:     int(a.config.JWTExpiry.Seconds()),
	}, nil
}
