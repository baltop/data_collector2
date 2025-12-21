package handlers

import (
	"fmt"
	"net/http"

	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// CheckConnection POST /api/sources/check
func (h *SourceConnectionHandler) CheckConnection(c *gin.Context) {
	var req models.CreateSourceConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Encrypt password if provided (simulate model creation)
	var encryptedPwd *string
	if req.Password != nil && *req.Password != "" {
		encrypted, err := services.EncryptPassword(*req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
			return
		}
		encryptedPwd = &encrypted
	}

	// Create temporary connection object for Fetcher
	// We don't save to DB.
	connection := models.SourceConnection{
		Name:              req.Name,
		DBType:            req.DBType,
		Host:              req.Host,
		Port:              req.Port,
		DatabaseName:      req.DatabaseName,
		Username:          req.Username,
		EncryptedPassword: encryptedPwd,
	}

	// Try to fetch something simple.
	// Query depends on DB Type.
	var query string
	switch req.DBType {
	case models.DBTypePostgres, models.DBTypeMySQL, models.DBTypeOracle:
		query = "SELECT 1"
	default:
		// For others, we might just try to connect (Fetcher implementation detail)
		query = "SELECT 1"
	}

	_, err := h.fetcher.Fetch(&connection, query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   fmt.Sprintf("Connection failed: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Successfully connected",
	})
}
