package helpers

import "testing"

func TestNormalizeMobileNumber(t *testing.T) {

	tests := []struct {
		name          string
		mobileNumber  string
		defaultRegion string
		expected      string
		wantErr       bool
	}{
		{
			name:          "Valid Indian number",
			mobileNumber:  "9876543210",
			defaultRegion: "IN",
			expected:      "+919876543210",
			wantErr:       false,
		},
		{
			name:          "Valid E164 number",
			mobileNumber:  "+919876543210",
			defaultRegion: "IN",
			expected:      "+919876543210",
			wantErr:       false,
		},
		{
			name:          "Empty mobile number",
			mobileNumber:  "",
			defaultRegion: "IN",
			expected:      "",
			wantErr:       true,
		},
		{
			name:          "Invalid mobile number",
			mobileNumber:  "12345",
			defaultRegion: "IN",
			expected:      "",
			wantErr:       true,
		},
		{
			name:          "Missing default region",
			mobileNumber:  "9876543210",
			defaultRegion: "",
			expected:      "",
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := NormalizeMobileNumber(
				tt.mobileNumber,
				tt.defaultRegion,
			)

			if (err != nil) != tt.wantErr {
				t.Errorf("NormalizeMobileNumber() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.expected {
				t.Errorf("NormalizeMobileNumber() = %v, want %v", got, tt.expected)
			}
		})
	}
}
