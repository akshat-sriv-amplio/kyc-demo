-- Investor Table

CREATE TABLE IF NOT EXISTS investors (
    id BIGSERIAL PRIMARY KEY,

    mobile_number VARCHAR(16) NOT NULL UNIQUE,

    investor_type VARCHAR(30) NOT NULL,

    mobile_verified_at TIMESTAMPTZ NOT NULL,

    kyc_status VARCHAR(30) NOT NULL DEFAULT 'NOT_STARTED',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_investor_kyc_status
    CHECK(
        kyc_status IN(
            'NOT_STARTED',
            'IN_PROGRESS',
            'SUBMITTED',
            'APPROVED',
            'REJECTED'
        )
    )
);

-- OTP TABLE 

CREATE TABLE IF NOT EXISTS otp_challenges(
    id BIGSERIAL PRIMARY KEY,

    mobile_number VARCHAR(16) NOT NULL,

    investor_type VARCHAR(30),

    purpose VARCHAR(20) NOT NULL,

    -- OTP Information 
    otp_hash BYTEA NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,

    attempts INTEGER NOT NULL DEFAULT 0,

    consumed_at TIMESTAMPTZ,

    -- OTP Verification Information
    verified_at TIMESTAMPTZ,
    

    -- Signup Verification token Information

    verification_token_hash BYTEA,

    verification_token_expires_at TIMESTAMPTZ,

    verification_token_consumed_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT check_otp_purpose
    CHECK (
        purpose IN (
            'SIGNUP',
            'LOGIN'
        )
    ),

    CONSTRAINT check_otp_attempts
    CHECK(
        attempts >=0
    ),

    CONSTRAINT check_signup_investor_type
    CHECK (
        purpose !='SIGNUP'
        OR investor_type IS NOT NULL 
    )
);

-- INDEXES

CREATE INDEX IF NOT EXISTS idx_otp_mobile_purpose
ON otp_challenges(mobile_number,purpose,created_at DESC);

CREATE INDEX IF NOT EXISTS idx_otp_expiry
ON otp_challenges(expires_at);

