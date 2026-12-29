package handlers

import (
	"back/dtos/requests"
	"back/dtos/responses"
	"back/factories"
	"back/services"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authFactory *factories.AuthFactory
}

func NewAuthHandler(authFactory *factories.AuthFactory) *AuthHandler {
	return &AuthHandler{
		authFactory: authFactory,
	}
}

// SendSignupMobileOTP sends an OTP to the investor's mobile number.
func (h *AuthHandler) SendSignupMobileOTP(c *gin.Context) {
	var req requests.SignUpMobileOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.authFactory.SendSignupMobileOTP(
		c.Request.Context(),
		req.MobileNumber,
		req.InvestorType,
	)

	if err != nil {
		log.Printf("SendSignupMobileOTP failed: %v", err)

		status := http.StatusInternalServerError
		message := "Failed to send signup OTP"

		switch {
		case errors.Is(err, factories.ErrInvestorAlreadyRegistered):
			status = http.StatusConflict
			message = err.Error()

		case errors.Is(err, factories.ErrOTPResendCooldown):
			status = http.StatusTooManyRequests
			message = err.Error()
		}

		c.JSON(status, responses.APIResponse{
			Success: false,
			Message: message,
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Success: true,
		Message: "Signup OTP sent successfully",
		Data:    result,
	})
}

// VerifySignupMobileOTP verifies the OTP submitted by the investor.
func (h *AuthHandler) VerifySignupMobileOTP(c *gin.Context) {
	var req requests.VerifyMobileOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.authFactory.VerifySignupMobileOTP(
		c.Request.Context(),
		req.MobileNumber,
		req.OTP,
	)

	if err != nil {
		status := http.StatusInternalServerError
		message := "Failed to verify signup OTP"

		switch {
		case errors.Is(err, factories.ErrInvalidOTP):
			status = http.StatusBadRequest
			message = err.Error()

		case errors.Is(err, factories.ErrOTPExpired):
			status = http.StatusGone
			message = err.Error()

		case errors.Is(err, factories.ErrOTPAlreadyUsed):
			status = http.StatusConflict
			message = err.Error()

		case errors.Is(err, factories.ErrOTPAttemptsExceeded):
			status = http.StatusTooManyRequests
			message = err.Error()
		}

		c.JSON(status, responses.APIResponse{
			Success: false,
			Message: message,
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Success: true,
		Message: "Mobile number verified successfully",
		Data:    result,
	})
}

// CompleteSignup creates the investor after successful OTP verification.
func (h *AuthHandler) CompleteSignup(c *gin.Context) {
	var req requests.CompleteSignUpRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.authFactory.CompleteSignup(
		c.Request.Context(),
		req.SignupVerificationToken,
	)

	if err != nil {
		status := http.StatusInternalServerError
		message := "Failed to complete signup"

		switch {
		case errors.Is(err, services.ErrInvalidSignupToken):
			status = http.StatusBadRequest
			message = err.Error()

		case errors.Is(err, services.ErrExpiredSignupToken):
			status = http.StatusGone
			message = err.Error()

		case errors.Is(err, services.ErrUsedSignupToken):
			status = http.StatusConflict
			message = err.Error()

		case errors.Is(err, services.ErrInvestorExists):
			status = http.StatusConflict
			message = err.Error()
		}

		c.JSON(status, responses.APIResponse{
			Success: false,
			Message: message,
		})
		return
	}

	c.JSON(http.StatusCreated, responses.APIResponse{
		Success: true,
		Message: "Signup completed successfully",
		Data:    result,
	})
}

// LoginOTP

func (h *AuthHandler) SendLoginMobileOTP(c *gin.Context) {
	var req requests.SendLoginOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Success: false,
			Message: "Invalid Request Payload",
		})
		return
	}

	result, err := h.authFactory.SendLoginMobileOTP(
		c.Request.Context(),
		req.MobileNumber,
	)

	if err != nil {
		switch {
		case errors.Is(err, factories.ErrInvestorNotFound):
			c.JSON(http.StatusNotFound, responses.APIResponse{
				Success: false,
				Message: "Investor is not registered, Please sign up.",
			})

		case errors.Is(err, factories.ErrOTPResendCooldown):
			c.JSON(http.StatusTooManyRequests, responses.APIResponse{
				Success: false,
				Message: err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, responses.APIResponse{
				Success: false,
				Message: "Failed to send login OTP",
			})
		}
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Success: true,
		Message: "Login OTP sent successfully",
		Data:    result,
	})
}

func (h *AuthHandler) VerifyLoginMobileOTP(c *gin.Context) {
	var req requests.VerifyLoginOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Success: false,
			Message: "Invalid request payload",
		})
		return
	}

	result, err := h.authFactory.VerifyLoginMobileOTP(
		c.Request.Context(),
		req.MobileNumber,
		req.OTP,
	)

	if err != nil {
		switch {
		case errors.Is(err, factories.ErrLoginOTPNotFound):
			c.JSON(http.StatusNotFound, responses.APIResponse{
				Success: false,
				Message: "Login OTP challenge not found",
			})

		case errors.Is(err, factories.ErrInvalidOTP):
			c.JSON(http.StatusUnauthorized, responses.APIResponse{
				Success: false,
				Message: "Invalid OTP",
			})

		case errors.Is(err, factories.ErrOTPExpired):
			c.JSON(http.StatusGone, responses.APIResponse{
				Success: false,
				Message: "OTP has expired",
			})

		case errors.Is(err, factories.ErrOTPAlreadyUsed):
			c.JSON(http.StatusConflict, responses.APIResponse{
				Success: false,
				Message: "OTP has already been used",
			})

		case errors.Is(err, factories.ErrOTPAttemptsExceeded):
			c.JSON(http.StatusTooManyRequests, responses.APIResponse{
				Success: false,
				Message: "Maximum OTP attempts exceeded",
			})

		case errors.Is(err, factories.ErrInvestorNotFound):
			c.JSON(http.StatusNotFound, responses.APIResponse{
				Success: false,
				Message: "Investor is not registered",
			})

		default:
			c.JSON(http.StatusInternalServerError, responses.APIResponse{
				Success: false,
				Message: "Failed to verify login OTP",
			})
		}
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Success: true,
		Message: "Login successful",
		Data:    result,
	})
}
