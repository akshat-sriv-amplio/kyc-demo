package data

import "time"

type Investor struct {
	ID               int64     `json:"id"`
	MobileNumber     string    `json:"mobileNumber"`
	InvestorType     string    `json:"investorType"`
	MobileVerifiedAt time.Time `json:"mobileVerifiedAt"`
	KYCStatus        string    `json:"kycStatus"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type OTPChallenge struct {
	ID                          int64
	MobileNumber                string
	InvestorType                *string
	Purpose                     string
	OTPHash                     []byte
	ExpiresAt                   time.Time
	Attempts                    int
	ConsumedAt                  *time.Time
	VerifiedAt                  *time.Time
	VerificationTokenHash       []byte
	VerificationTokenExpiresAt  *time.Time
	VerificationTokenConsumedAt *time.Time
	CreatedAt                   time.Time
}

type InvestorType string

const (
	InvestorTypeIndividual InvestorType = "INDIVIDUAL"
	InvestorTypeCorporate  InvestorType = "CORPORATE"
)

type KYCStatus string

const (
	KYCStatusNotStarted KYCStatus = "NOT_STARTED"
	KYCStatusInProgress KYCStatus = "IN_PROGRESS"
	KYCStatusSubmitted  KYCStatus = "SUBMITTED"
	KYCStatusApproved   KYCStatus = "APPROVED"
	KYCStatusRejected   KYCStatus = "REJECTED"
)

type OTPPurpose string

const (
	OTPPurposeSignup OTPPurpose = "SIGNUP"
	OTPPurposeLogin  OTPPurpose = "LOGIN"
)
