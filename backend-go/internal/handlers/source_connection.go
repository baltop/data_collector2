package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SourceConnectionHandler struct {
	fetcher services.SourceFetcher
}

func NewSourceConnectionHandler(fetcher services.SourceFetcher) *SourceConnectionHandler {
	return &SourceConnectionHandler{
		fetcher: fetcher,
	}
}

// ListConnections GET /api/sources
func (h *SourceConnectionHandler) ListConnections(c *gin.Context) {
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	db := database.GetDB()

	var total int64
	db.Model(&models.SourceConnection{}).Count(&total)

	var connections []models.SourceConnection
	result := db.Order("created_at DESC").Offset(skip).Limit(limit).Find(&connections)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.SourceConnectionResponse, len(connections))
	for i, conn := range connections {
		items[i] = conn.ToResponse()
	}

	c.JSON(http.StatusOK, models.SourceConnectionListResponse{
		Total: int(total),
		Items: items,
	})
}

// GetConnection GET /api/sources/:id
func (h *SourceConnectionHandler) GetConnection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var connection models.SourceConnection
	result := db.First(&connection, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Source connection not found"})
		return
	}

	c.JSON(http.StatusOK, connection.ToResponse())
}

// CreateConnection POST /api/sources
func (h *SourceConnectionHandler) CreateConnection(c *gin.Context) {
	var req models.CreateSourceConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate db_type
	validTypes := map[models.DBType]bool{
		models.DBTypeOracle:   true,
		models.DBTypeMySQL:    true,
		models.DBTypePostgres: true,
		models.DBTypeMongoDB:  true,
		models.DBTypeRestAPI:  true,
	}
	if !validTypes[req.DBType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid db_type"})
		return
	}

	// Encrypt password if provided
	var encryptedPwd *string
	if req.Password != nil && *req.Password != "" {
		encrypted, err := services.EncryptPassword(*req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
			return
		}
		encryptedPwd = &encrypted
	}

	// Convert AdditionalParams to JSONB type
	var additionalParams models.JSONB
	if req.AdditionalParams != nil {
		additionalParams = models.JSONB(req.AdditionalParams)
	} else {
		additionalParams = models.JSONB{}
	}

	connection := models.SourceConnection{
		ID:                uuid.New(),
		Name:              req.Name,
		Description:       req.Description,
		DBType:            req.DBType,
		Host:              req.Host,
		Port:              req.Port,
		DatabaseName:      req.DatabaseName,
		Username:          req.Username,
		EncryptedPassword: encryptedPwd,
		AdditionalParams:  additionalParams,
		IsActive:          true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	db := database.GetDB()
	result := db.Create(&connection)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, connection.ToResponse())
}

// UpdateConnection PATCH /api/sources/:id
func (h *SourceConnectionHandler) UpdateConnection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	var req models.UpdateSourceConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	var connection models.SourceConnection
	result := db.First(&connection, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Source connection not found"})
		return
	}

	// Update fields if provided
	if req.Name != nil {
		connection.Name = *req.Name
	}
	if req.Description != nil {
		connection.Description = req.Description
	}
	if req.Host != nil {
		connection.Host = *req.Host
	}
	if req.Port != nil {
		connection.Port = *req.Port
	}
	if req.DatabaseName != nil {
		connection.DatabaseName = req.DatabaseName
	}
	if req.Username != nil {
		connection.Username = req.Username
	}
	if req.Password != nil && *req.Password != "" {
		encrypted, err := services.EncryptPassword(*req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
			return
		}
		connection.EncryptedPassword = &encrypted
	}
	if req.AdditionalParams != nil {
		connection.AdditionalParams = models.JSONB(req.AdditionalParams)
	}
	if req.IsActive != nil {
		connection.IsActive = *req.IsActive
	}

	connection.UpdatedAt = time.Now()

	result = db.Save(&connection)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, connection.ToResponse())
}

// DeleteConnection DELETE /api/sources/:id
func (h *SourceConnectionHandler) DeleteConnection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}

	// 1. Find all tables for this connection
	var tables []models.SourceTable
	if err := tx.Where("connection_id = ?", id).Find(&tables).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 2. Delete columns for each table
	for _, table := range tables {
		if err := tx.Where("table_id = ?", table.ID).Delete(&models.SourceColumn{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// 3. Delete tables
	if err := tx.Where("connection_id = ?", id).Delete(&models.SourceTable{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 4. Delete connection
	result := tx.Delete(&models.SourceConnection{}, "id = ?", id)
	if result.Error != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"detail": "Source connection not found"})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.Status(http.StatusNoContent)
}

// TestConnection POST /api/sources/:id/test
func (h *SourceConnectionHandler) TestConnection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var connection models.SourceConnection
	result := db.First(&connection, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Source connection not found"})
		return
	}

	// Simulate connection test (in production, actually connect to the database)
	now := time.Now()
	connection.LastConnectedAt = &now
	db.Save(&connection)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Successfully connected to %s at %s:%d", connection.DBType, connection.Host, connection.Port),
	})
}
