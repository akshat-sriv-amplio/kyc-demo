package helpers

import (
	"bytes"
	"testing"
)

func TestGenerateVerificationToken(t *testing.T) {
	token, err := GenerateVerificationToken()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token == "" {
		t.Fatal("expected token, got empty string")
	}

	// 32 bytes encoded as unpadded Base64URL = 43 characters.
	if len(token) != 43 {
		t.Errorf("expected token length 43, got %d", len(token))
	}

	secondToken, err := GenerateVerificationToken()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token == secondToken {
		t.Error("expected two generated tokens to be different")
	}
}

func TestHashVerificationToken(t *testing.T) {
	token := "sample-verification-token"

	hash, err := HashVerificationToken(token)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(hash) != 32 {
		t.Errorf("expected SHA-256 hash length 32, got %d", len(hash))
	}
}

func TestVerifyVerificationToken(t *testing.T) {
	token := "sample-verification-token"

	hash, err := HashVerificationToken(token)
	if err != nil {
		t.Fatalf("hashing failed: %v", err)
	}

	valid, err := VerifyVerificationToken(token, hash)
	if err != nil {
		t.Fatalf("verification failed: %v", err)
	}

	if !valid {
		t.Error("expected token to be valid")
	}

	valid, err = VerifyVerificationToken("wrong-token", hash)
	if err != nil {
		t.Fatalf("verification failed: %v", err)
	}

	if valid {
		t.Error("expected wrong token to be invalid")
	}
}

func TestHashVerificationTokenEmpty(t *testing.T) {
	_, err := HashVerificationToken("")

	if err == nil {
		t.Error("expected error for empty token")
	}
}

func TestVerifyVerificationTokenInvalidHash(t *testing.T) {
	valid, err := VerifyVerificationToken(
		"sample-token",
		[]byte("invalid"),
	)

	if err == nil {
		t.Error("expected error for invalid stored hash")
	}

	if valid {
		t.Error("expected invalid token result")
	}
}

func TestHashVerificationTokenConsistency(t *testing.T) {
	token := "sample-verification-token"

	hash1, err := HashVerificationToken(token)
	if err != nil {
		t.Fatal(err)
	}

	hash2, err := HashVerificationToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(hash1, hash2) {
		t.Error("expected same token to produce same hash")
	}
}
