package responses

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type SendSignupOTPData struct {
	MobileNumber       string `json:"mobileNumber"`
	OTP                string `json:"otp,omitempty"`
	ExpiresIn          int    `json:"expiresIn"`
	ResendAfterSeconds int    `json:"resendAfterSeconds"`
}

type VerifyMobileOTPData struct {
	Verified                bool   `json:"verified"`
	SignupVerificationToken string `json:"signupVerificationToken"`
}

type CompleteSignUpData struct {
	InvestorID   int64  `json:"investorId"`
	MobileNumber string `json:"mobileNumber"`
	InvestorType string `json:"investorType"`
	KYCStatus    string `json:"kycStatus"`

	AccessToken string `json:"accessToken"`
	TokenType   string `json:"tokenType"`
	ExpiresIn   int    `json:"expiresIn"`
}

type SendLoginOTPData struct {
	MobileNumber       string `json:"mobileNumber"`
	OTP                string `json:"otp,omitempty"`
	ExpiresIn          int    `json:"expiresIn"`
	ResendAfterSeconds int    `json:"resendAfterSeconds"`
}

type VerifyLoginOTPData struct {
	Authenticated bool   `json:"authenticated"`
	InvestorID    int64  `json:"investorId"`
	MobileNumber  string `json:"mobileNumber"`
	InvestorType  string `json:"investorType"`
	KYCStatus     string `json:"kycStatus"`

	AccessToken string `json:"accessToken"`
	TokenType   string `json:"tokenType"`
	ExpiresIn   int    `json:"expiresIn"`
}
