package helpers

import (
	"errors"
	"strings"
)

const (
	InvestorTypeIndividual = "INDIVIDUAL"
	InvestorTypeCorporate  = "CORPORATE"
)

// IsValidInvestorType checks whether the supplied investor type is supported.
func IsValidInvestorType(investorType string) bool {
	switch strings.ToUpper(strings.TrimSpace(investorType)) {
	case InvestorTypeIndividual, InvestorTypeCorporate:
		return true
	default:
		return false
	}
}

// NormalizeInvestorType validates and normalizes the investor type.
func NormalizeInvestorType(investorType string) (string, error) {
	normalizedType := strings.ToUpper(strings.TrimSpace(investorType))

	if normalizedType == "" {
		return "", errors.New("investor type is required")
	}

	if !IsValidInvestorType(normalizedType) {
		return "", errors.New("invalid investor type")
	}

	return normalizedType, nil
}
