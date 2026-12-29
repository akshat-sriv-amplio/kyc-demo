package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"back/helpers"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := "test-secret-key-for-jwt"

	validToken, err := helpers.GenerateJWT(
		123,
		helpers.InvestorTypeIndividual,
		secret,
		time.Hour,
	)
	if err != nil {
		t.Fatalf("failed to generate test JWT: %v", err)
	}

	tests := []struct {
		name           string
		authorization  string
		expectedStatus int
	}{
		{
			name:           "Missing authorization header",
			authorization:  "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid authorization format",
			authorization:  "Basic some-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid JWT",
			authorization:  "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Valid JWT",
			authorization:  "Bearer " + validToken,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()

			router.Use(AuthMiddleware(secret))

			router.GET("/protected", func(c *gin.Context) {
				investorID, exists := c.Get(InvestorIDContextKey)
				if !exists {
					t.Fatal("investor ID not found in Gin context")
				}

				investorType, exists := c.Get(InvestorTypeContextKey)
				if !exists {
					t.Fatal("investor type not found in Gin context")
				}

				if investorID != int64(123) {
					t.Errorf("expected investor ID 123, got %v", investorID)
				}

				if investorType != helpers.InvestorTypeIndividual {
					t.Errorf("unexpected investor type: %v", investorType)
				}

				c.JSON(http.StatusOK, gin.H{"message": "authorized"})
			})

			request := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)
			request.Header.Set("Authorization", tt.authorization)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedStatus,
					recorder.Code,
				)
			}
		})
	}
}
