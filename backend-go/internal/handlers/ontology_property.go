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

type OntologyPropertyHandler struct{}

func NewOntologyPropertyHandler() *OntologyPropertyHandler {
	return &OntologyPropertyHandler{}
}

// ListProperties GET /api/ontology/properties
func (h *OntologyPropertyHandler) ListProperties(c *gin.Context) {
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	typeIDStr := c.Query("type_id")

	db := database.GetDB()
	query := db.Model(&models.OntologyProperty{})

	// Filter by type_id if provided
	if typeIDStr != "" {
		typeID, err := uuid.Parse(typeIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid type_id format"})
			return
		}
		query = query.Where("type_id = ?", typeID)
	}

	var total int64
	query.Count(&total)

	var properties []models.OntologyProperty
	result := query.Order("ordinal_position ASC, created_at DESC").Offset(skip).Limit(limit).Find(&properties)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.OntologyPropertyResponse, len(properties))
	for i, p := range properties {
		items[i] = p.ToResponse()
	}

	c.JSON(http.StatusOK, models.OntologyPropertyListResponse{
		Total: int(total),
		Items: items,
	})
}

// GetProperty GET /api/ontology/properties/:id
func (h *OntologyPropertyHandler) GetProperty(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var property models.OntologyProperty
	result := db.First(&property, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Ontology property not found"})
		return
	}

	c.JSON(http.StatusOK, property.ToResponse())
}

// CreateProperty POST /api/ontology/properties
func (h *OntologyPropertyHandler) CreateProperty(c *gin.Context) {
	var req models.CreateOntologyPropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate data type
	validTypes := map[models.PropertyDataType]bool{
		models.PropertyDataTypeString:   true,
		models.PropertyDataTypeInteger:  true,
		models.PropertyDataTypeFloat:    true,
		models.PropertyDataTypeBoolean:  true,
		models.PropertyDataTypeDate:     true,
		models.PropertyDataTypeDatetime: true,
		models.PropertyDataTypeJSON:     true,
	}
	if !validTypes[req.DataType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data_type"})
		return
	}

	db := database.GetDB()

	// Verify type exists
	var typeExists int64
	db.Model(&models.OntologyType{}).Where("id = ?", req.TypeID).Count(&typeExists)
	if typeExists == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ontology type not found"})
		return
	}

	property := models.OntologyProperty{
		ID:           uuid.New(),
		TypeID:       req.TypeID,
		PropertyKey:  req.PropertyKey,
		DisplayName:  req.DisplayName,
		DataType:     req.DataType,
		IsPrimaryKey: req.IsPrimaryKey,
		IsRequired:   req.IsRequired,
		IsSearchable: req.IsSearchable,
		Description:  req.Description,
		DefaultValue: req.DefaultValue,
		OrdinalPos:   req.OrdinalPos,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	result := db.Create(&property)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, property.ToResponse())
}

// UpdateProperty PATCH /api/ontology/properties/:id
func (h *OntologyPropertyHandler) UpdateProperty(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	var req models.UpdateOntologyPropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	var property models.OntologyProperty
	result := db.First(&property, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Ontology property not found"})
		return
	}

	// Update fields if provided
	if req.PropertyKey != nil {
		property.PropertyKey = *req.PropertyKey
	}
	if req.DisplayName != nil {
		property.DisplayName = *req.DisplayName
	}
	if req.DataType != nil {
		property.DataType = *req.DataType
	}
	if req.IsPrimaryKey != nil {
		property.IsPrimaryKey = *req.IsPrimaryKey
	}
	if req.IsRequired != nil {
		property.IsRequired = *req.IsRequired
	}
	if req.IsSearchable != nil {
		property.IsSearchable = *req.IsSearchable
	}
	if req.Description != nil {
		property.Description = req.Description
	}
	if req.DefaultValue != nil {
		property.DefaultValue = req.DefaultValue
	}
	if req.OrdinalPos != nil {
		property.OrdinalPos = *req.OrdinalPos
	}

	property.UpdatedAt = time.Now()

	result = db.Save(&property)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, property.ToResponse())
}

// DeleteProperty DELETE /api/ontology/properties/:id
func (h *OntologyPropertyHandler) DeleteProperty(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	// First delete associated mapping rules
	db.Delete(&models.MappingRule{}, "ontology_property_id = ?", id)

	result := db.Delete(&models.OntologyProperty{}, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Ontology property not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
