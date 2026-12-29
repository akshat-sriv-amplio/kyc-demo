package requests

type SignUpMobileOTPRequest struct {
	MobileNumber string `json:"mobileNumber" binding:"required"`
	InvestorType string `json:"investorType" binding:"required"`
}

type VerifyMobileOTPRequest struct {
	MobileNumber string `json:"mobileNumber" binding:"required"`
	OTP          string `json:"otp" binding:"required,len=6"`
}

type CompleteSignUpRequest struct {
	SignupVerificationToken string `json:"signupVerificationToken" binding:"required"`
}

type SendLoginOTPRequest struct {
	MobileNumber string `json:"mobileNumber" binding:"required"`
}

type VerifyLoginOTPRequest struct {
	MobileNumber string `json:"mobileNumber" binding:"required"`
	OTP          string `json:"otp" binding:"required"`
}
