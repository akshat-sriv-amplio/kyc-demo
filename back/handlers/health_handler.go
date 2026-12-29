package handlers

import (
	"context"
	// "database/sql"

	// "encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HealthCheck(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Server is running",
	})
}

func ReadinessCheck(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			3*time.Second,
		)
		defer cancel()

		if err := db.Ping(ctx); err != nil {

			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"message": "Database is unavailable",
			})

			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Application and database are ready",
		})
	}
}
