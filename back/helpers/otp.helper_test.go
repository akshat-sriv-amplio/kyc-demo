package helpers

import (
	"testing"
)

func TestGenerateRandomOTP(t *testing.T) {

	otp, err := GenerateRandomOTP()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(otp) != 6 {
		t.Errorf("expected 6 digit OTP, got %s", otp)
	}
}

func TestHashAndVerifyOTP(t *testing.T) {

	secret := "test-secret-key"

	otp := "483921"

	hash, err := HashOTP(otp, secret)

	if err != nil {
		t.Fatalf("HashOTP failed: %v", err)
	}

	// Correct OTP should pass.
	valid, err := VerifyOTP(otp, hash, secret)

	if err != nil {
		t.Fatalf("VerifyOTP failed: %v", err)
	}

	if !valid {
		t.Error("expected OTP verification to succeed")
	}

	// Incorrect OTP should fail.
	valid, err = VerifyOTP("123456", hash, secret)

	if err != nil {
		t.Fatalf("VerifyOTP failed: %v", err)
	}

	if valid {
		t.Error("expected OTP verification to fail")
	}
}

func TestHashOTPInvalidInput(t *testing.T) {

	tests := []string{
		"",
		"12345",
		"1234567",
		"abcdef",
	}

	for _, otp := range tests {

		_, err := HashOTP(otp, "test-secret")

		if err == nil {
			t.Errorf("expected error for OTP: %s", otp)
		}
	}
}
