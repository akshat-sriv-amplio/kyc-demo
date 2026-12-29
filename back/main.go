package main

import (
	"back/data"
	"back/factories"
	"back/middlewares"
	"back/routes"
	"back/services"

	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Could not load .env:", err)
	}

	// Initialize PostgreSQL
	dbCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	db, err := data.NewPostgresDB(dbCtx)
	cancel()

	if err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully!")

	// Initialize services
	investorService := services.NewInvestorService(db)
	otpService := services.NewOTPService(db)
	signupService := services.NewSignupService(db)

	// Load authentication configuration
	otpHashSecret := os.Getenv("OTP_HASH_SECRET")
	if otpHashSecret == "" {
		log.Fatal("OTP_HASH_SECRET is missing")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is missing")
	}

	jwtExpiry := time.Duration(
		getEnvInt("JWT_EXPIRY_HOURS", 24),
	) * time.Hour

	if jwtExpiry <= 0 {
		log.Fatal("JWT_EXPIRY_HOURS must be greater than zero")
	}

	authConfig := factories.AuthFactoryConfig{
		DefaultPhoneRegion:      getEnv("DEFAULT_PHONE_REGION", "IN"),
		OTPExpiry:               time.Duration(getEnvInt("OTP_EXPIRY_SECONDS", 300)) * time.Second,
		OTPResendCooldown:       time.Duration(getEnvInt("OTP_RESEND_COOLDOWN_SECONDS", 60)) * time.Second,
		OTPMaxAttempts:          getEnvInt("OTP_MAX_ATTEMPTS", 5),
		VerificationTokenExpiry: time.Duration(getEnvInt("VERIFICATION_TOKEN_EXPIRY_SECONDS", 600)) * time.Second,
		OTPHashSecret:           otpHashSecret,
		ExposeOTPInResponse:     getEnvBool("EXPOSE_OTP_IN_RESPONSE", false),

		JWTSecret: jwtSecret,
		JWTExpiry: jwtExpiry,
	}

	// Initialize AuthFactory
	authFactory := factories.NewAuthFactory(
		investorService,
		otpService,
		signupService,
		authConfig,
	)

	// Initialize Gin
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	frontendOrigin := getEnv(
		"FRONTEND_ORIGIN",
		"http://localhost:5173",
	)
	router.Use(
		middlewares.CORSMiddleware(frontendOrigin),
		gin.Logger(),
		gin.Recovery(),
	)
	// Register routes
	routes.RegisteredRoutes(router, db, authFactory, jwtSecret)

	port := getEnv("APP_PORT", "8080")

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	go func() {
		log.Println("KYC server running on port", port)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server error:", err)
		}
	}()

	// Wait for shutdown signal
	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	<-stopCtx.Done()

	log.Println("Shutting down KYC server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("Server shutdown error:", err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}
