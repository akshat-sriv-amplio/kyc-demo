package helpers

import (
	"errors"
	"fmt"
	"strconv"

	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
)

func GenerateRandomOTP() (string, error) {
	const otpRange = 1000000

	max := uint64(otpRange)

	randomBytes := make([]byte, 8)

	limit := ^uint64(0) - (^uint64(0) % max)

	var randomNumber uint64

	for {
		if _, err := rand.Read(randomBytes); err != nil {
			return "", err
		}

		randomNumber = binary.BigEndian.Uint64(randomBytes)

		if randomNumber < limit {
			break
		}

	}

	otp := randomNumber % max

	return fmt.Sprintf("%06d", otp), nil
}

func HashOTP(otp string, secret string) ([]byte, error) {
	if len(otp) != 6 {
		return nil, errors.New("OTP must contain exactly 6 digits !")
	}
	if _, err := strconv.Atoi(otp); err != nil {
		return nil, errors.New("OTP must contain only digits")
	}

	if secret == "" {
		return nil, errors.New("OTP hash secret is required")
	}

	h := hmac.New(sha256.New, []byte(secret))

	h.Write([]byte(otp))

	return h.Sum(nil), nil
}

func VerifyOTP(
	submittedOTP string,
	storedHash []byte,
	secret string,
) (bool, error) {

	submittedHash, err := HashOTP(submittedOTP, secret)

	if err != nil {
		return false, err
	}

	return hmac.Equal(submittedHash, storedHash), nil
}
