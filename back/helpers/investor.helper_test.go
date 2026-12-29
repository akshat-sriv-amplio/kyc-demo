package helpers

import "testing"

func TestNormalizeInvestorType(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expected      string
		expectedError bool
	}{
		{
			name:     "valid individual",
			input:    "INDIVIDUAL",
			expected: InvestorTypeIndividual,
		},
		{
			name:     "lowercase individual",
			input:    "individual",
			expected: InvestorTypeIndividual,
		},
		{
			name:     "individual with spaces",
			input:    " Individual ",
			expected: InvestorTypeIndividual,
		},
		{
			name:     "valid corporate",
			input:    "CORPORATE",
			expected: InvestorTypeCorporate,
		},
		{
			name:     "lowercase corporate",
			input:    "corporate",
			expected: InvestorTypeCorporate,
		},
		{
			name:          "unsupported investor type",
			input:         "PARTNERSHIP",
			expectedError: true,
		},
		{
			name:          "empty investor type",
			input:         "",
			expectedError: true,
		},
		{
			name:          "whitespace investor type",
			input:         "   ",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NormalizeInvestorType(tt.input)

			if tt.expectedError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestIsValidInvestorType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"individual", "INDIVIDUAL", true},
		{"lowercase individual", "individual", true},
		{"corporate", "CORPORATE", true},
		{"unsupported", "PARTNERSHIP", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidInvestorType(tt.input)

			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
