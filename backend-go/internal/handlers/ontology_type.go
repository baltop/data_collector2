package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OntologyTypeHandler struct{}

func NewOntologyTypeHandler() *OntologyTypeHandler {
	return &OntologyTypeHandler{}
}

// ListTypes GET /api/ontology/types
func (h *OntologyTypeHandler) ListTypes(c *gin.Context) {
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	db := database.GetDB()

	var total int64
	db.Model(&models.OntologyType{}).Count(&total)

	var types []models.OntologyType
	result := db.Preload("Properties").Order("created_at DESC").Offset(skip).Limit(limit).Find(&types)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.OntologyTypeResponse, len(types))
	for i, t := range types {
		items[i] = t.ToResponse()
	}

	c.JSON(http.StatusOK, models.OntologyTypeListResponse{
		Total: int(total),
		Items: items,
	})
}

// GetType GET /api/ontology/types/:id
func (h *OntologyTypeHandler) GetType(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var ontologyType models.OntologyType
	result := db.Preload("Properties").First(&ontologyType, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Ontology type not found"})
		return
	}

	c.JSON(http.StatusOK, ontologyType.ToResponse())
}

// CreateType POST /api/ontology/types
func (h *OntologyTypeHandler) CreateType(c *gin.Context) {
	var req models.CreateOntologyTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ontologyType := models.OntologyType{
		ID:          uuid.New(),
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		IconName:    req.IconName,
		Color:       req.Color,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	db := database.GetDB()
	result := db.Create(&ontologyType)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, ontologyType.ToResponse())
}

// UpdateType PATCH /api/ontology/types/:id
func (h *OntologyTypeHandler) UpdateType(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	var req models.UpdateOntologyTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	var ontologyType models.OntologyType
	result := db.First(&ontologyType, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Ontology type not found"})
		return
	}

	// Update fields if provided
	if req.Name != nil {
		ontologyType.Name = *req.Name
	}
	if req.DisplayName != nil {
		ontologyType.DisplayName = *req.DisplayName
	}
	if req.Description != nil {
		ontologyType.Description = req.Description
	}
	if req.IconName != nil {
		ontologyType.IconName = req.IconName
	}
	if req.Color != nil {
		ontologyType.Color = req.Color
	}
	if req.IsActive != nil {
		ontologyType.IsActive = *req.IsActive
	}

	ontologyType.UpdatedAt = time.Now()

	result = db.Save(&ontologyType)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	// Reload with properties
	db.Preload("Properties").First(&ontologyType, "id = ?", id)
	c.JSON(http.StatusOK, ontologyType.ToResponse())
}

// DeleteType DELETE /api/ontology/types/:id
func (h *OntologyTypeHandler) DeleteType(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	// First delete associated properties
	db.Delete(&models.OntologyProperty{}, "type_id = ?", id)

	result := db.Delete(&models.OntologyType{}, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Ontology type not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
