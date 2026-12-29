package middlewares

import (
	"net/http"
	"strconv"
	"strings"

	"back/dtos/responses"
	"back/helpers"

	"github.com/gin-gonic/gin"
)

const (
	InvestorIDContextKey   = "investorID"
	InvestorTypeContextKey = "investorType"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Read Authorization header.
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.APIResponse{
				Success: false,
				Message: "Authorization header is required",
			})
			return
		}

		// 2. Extract Bearer token.
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.APIResponse{
				Success: false,
				Message: "Authorization header must use Bearer token",
			})
			return
		}

		tokenString := parts[1]

		// 3. Validate JWT.
		claims, err := helpers.ValidateJWT(tokenString, jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.APIResponse{
				Success: false,
				Message: "Invalid or expired access token",
			})
			return
		}

		// 4. Extract investor ID from JWT subject.
		investorID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || investorID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.APIResponse{
				Success: false,
				Message: "Invalid access token claims",
			})
			return
		}

		// 5. Store authenticated investor information in Gin context.
		c.Set(InvestorIDContextKey, investorID)
		c.Set(InvestorTypeContextKey, claims.InvestorType)

		// 6. Continue to the protected handler.
		c.Next()
	}
}
