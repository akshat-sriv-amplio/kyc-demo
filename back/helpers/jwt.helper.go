package helpers

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const JWTIssuer = "kycdemo-api"

var ErrInvalidJWT = errors.New("Invalid or expired JWT")

type JWTClaims struct {
	InvestorType string `json:"investorType"`
	jwt.RegisteredClaims
}

// Creates Signed JWT for authenticated investor.
func GenerateJWT(
	investorID int64,
	investorType string,
	secret string,
	expiry time.Duration,
) (string, error) {

	if investorID <= 0 {
		return "", errors.New("Invalid Investor ID")
	}

	if !IsValidInvestorType(investorType) {
		return "", errors.New("Invalid Investor Type")
	}

	if secret == "" {
		return "", errors.New("JWT Secret is empty")
	}

	if expiry <= 0 {
		return "", errors.New("JWT Expiry duration must be positive")
	}

	now := time.Now()

	claims := JWTClaims{
		InvestorType: investorType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(investorID, 10),
			Issuer:    JWTIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("Failed to sign JWT : %w", err)
	}

	return signedToken, nil
}

func ValidateJWT(tokenString string, secret string) (*JWTClaims, error) {
	if tokenString == "" || secret == "" {
		return nil, ErrInvalidJWT
	}

	claims := &JWTClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidJWT
			}

			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(JWTIssuer),
	)

	if err != nil || token == nil || !token.Valid {
		return nil, ErrInvalidJWT
	}

	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		return nil, ErrInvalidJWT
	}

	investorID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || investorID <= 0 {
		return nil, ErrInvalidJWT
	}

	if !IsValidInvestorType(claims.InvestorType) {
		return nil, ErrInvalidJWT
	}

	return claims, nil

}
