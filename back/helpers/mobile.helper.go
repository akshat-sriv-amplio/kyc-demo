package helpers

import (
	"errors"
	"strings"

	"github.com/nyaruka/phonenumbers/v2"
)

func NormalizeMobileNumber(
	mobileNumber string,
	defaultRegion string,
) (string, error) {
	mobileNumber = strings.TrimSpace(mobileNumber)

	if mobileNumber == "" {
		return "", errors.New("Mobile Number is Required !")
	}

	defaultRegion = strings.ToUpper(strings.TrimSpace(defaultRegion))

	if defaultRegion == "" {
		return "", errors.New("Default Region is Required !")
	}

	parsedNumber, err := phonenumbers.Parse(
		mobileNumber,
		defaultRegion,
	)

	if err != nil {
		return "", errors.New("Invalid Mobile Number.")
	}

	if !phonenumbers.IsValidNumber(parsedNumber) {
		return "", errors.New("Invalid Mobile Number.")
	}

	numberType := phonenumbers.GetNumberType(parsedNumber)

	if numberType != phonenumbers.MOBILE &&
		numberType != phonenumbers.FIXED_LINE_OR_MOBILE {
		return "", errors.New("Number is not a valid Mobile Number")
	}

	normalizedNumber := phonenumbers.Format(
		parsedNumber,
		phonenumbers.E164,
	)

	return normalizedNumber, nil
}

func isValidMobileNumber(
	mobileNumber string,
	defaultRegion string,
) bool {
	_, err := NormalizeMobileNumber(mobileNumber, defaultRegion)

	return err == nil
}
