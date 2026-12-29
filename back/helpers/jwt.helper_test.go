package helpers

import (
	"testing"
	"time"
)

func TestGenerateAndValidateJWT(t *testing.T) {
	secret := "test-secret-for-jwt"

	token, err := GenerateJWT(
		1,
		"INDIVIDUAL",
		secret,
		time.Hour,
	)

	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	claims, err := ValidateJWT(token, secret)

	if err != nil {
		t.Fatalf("failed to validate JWT: %v", err)
	}

	if claims.Subject != "1" {
		t.Errorf("expected investor ID 1, got %s", claims.Subject)
	}

	if claims.InvestorType != "INDIVIDUAL" {
		t.Errorf("unexpected investor type: %s", claims.InvestorType)
	}
}

func TestValidateJWTWithWrongSecret(t *testing.T) {
	token, err := GenerateJWT(
		1,
		"INDIVIDUAL",
		"correct-secret",
		time.Hour,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateJWT(token, "wrong-secret")

	if err == nil {
		t.Fatal("expected validation to fail with wrong secret")
	}
}
