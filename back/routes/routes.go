package routes

import (
	"back/factories"
	"back/handlers"

	"back/middlewares"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisteredRoutes(
	router *gin.Engine,
	db *pgxpool.Pool,
	authFactory *factories.AuthFactory,
	jwtSecret string,
) {
	// Health routes
	router.GET("/health", handlers.HealthCheck)
	router.GET("/ready", handlers.ReadinessCheck(db))

	// Auth handler
	authHandler := handlers.NewAuthHandler(authFactory)

	// Auth routes
	authRoutes := router.Group("/api/v1/auth")
	{
		// Sign-up routes
		signupRoutes := authRoutes.Group("/sign-up")
		{
			signupRoutes.POST("/send-otp", authHandler.SendSignupMobileOTP)
			signupRoutes.POST("/verify-otp", authHandler.VerifySignupMobileOTP)
			signupRoutes.POST("/complete", authHandler.CompleteSignup)
		}

		// Login Routes
		loginRoutes := authRoutes.Group("/login")
		{
			loginRoutes.POST("/send-otp", authHandler.SendLoginMobileOTP)
			loginRoutes.POST("/verify-otp", authHandler.VerifyLoginMobileOTP)
		}
	}

	// KYC Routes
	kycRoutes := router.Group("/api/v1/kyc")
	kycRoutes.Use(middlewares.AuthMiddleware(jwtSecret))
}
