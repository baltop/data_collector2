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

type MappingRuleHandler struct{}

func NewMappingRuleHandler() *MappingRuleHandler {
	return &MappingRuleHandler{}
}

// ListRules GET /api/mappings
func (h *MappingRuleHandler) ListRules(c *gin.Context) {
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	propertyIDStr := c.Query("property_id")
	columnIDStr := c.Query("column_id")

	db := database.GetDB()
	query := db.Model(&models.MappingRule{})

	// Filter by property_id if provided
	if propertyIDStr != "" {
		propertyID, err := uuid.Parse(propertyIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid property_id format"})
			return
		}
		query = query.Where("ontology_property_id = ?", propertyID)
	}

	// Filter by column_id if provided
	if columnIDStr != "" {
		columnID, err := uuid.Parse(columnIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid column_id format"})
			return
		}
		query = query.Where("source_column_id = ?", columnID)
	}

	var total int64
	query.Count(&total)

	var rules []models.MappingRule
	result := query.Order("created_at DESC").Offset(skip).Limit(limit).Find(&rules)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.MappingRuleResponse, len(rules))
	for i, r := range rules {
		items[i] = r.ToResponse()
	}

	c.JSON(http.StatusOK, models.MappingRuleListResponse{
		Total: int(total),
		Items: items,
	})
}

// GetRule GET /api/mappings/:id
func (h *MappingRuleHandler) GetRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var rule models.MappingRule
	result := db.Preload("SourceColumn").Preload("OntologyProperty").First(&rule, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Mapping rule not found"})
		return
	}

	c.JSON(http.StatusOK, rule.ToDetailResponse())
}

// CreateRule POST /api/mappings
func (h *MappingRuleHandler) CreateRule(c *gin.Context) {
	var req models.CreateMappingRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	// Verify source column exists
	var columnExists int64
	db.Model(&models.SourceColumn{}).Where("id = ?", req.SourceColumnID).Count(&columnExists)
	if columnExists == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Source column not found"})
		return
	}

	// Verify ontology property exists
	var propertyExists int64
	db.Model(&models.OntologyProperty{}).Where("id = ?", req.OntologyPropertyID).Count(&propertyExists)
	if propertyExists == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ontology property not found"})
		return
	}

	rule := models.MappingRule{
		ID:                  uuid.New(),
		SourceColumnID:      req.SourceColumnID,
		OntologyPropertyID:  req.OntologyPropertyID,
		TransformExpression: req.TransformExpression,
		IsActive:            true,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	result := db.Create(&rule)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, rule.ToResponse())
}

// UpdateRule PATCH /api/mappings/:id
func (h *MappingRuleHandler) UpdateRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	var req models.UpdateMappingRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	var rule models.MappingRule
	result := db.First(&rule, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Mapping rule not found"})
		return
	}

	// Update fields if provided
	if req.TransformExpression != nil {
		rule.TransformExpression = req.TransformExpression
	}
	if req.IsActive != nil {
		rule.IsActive = *req.IsActive
	}

	rule.UpdatedAt = time.Now()

	result = db.Save(&rule)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, rule.ToResponse())
}

// DeleteRule DELETE /api/mappings/:id
func (h *MappingRuleHandler) DeleteRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	result := db.Delete(&models.MappingRule{}, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Mapping rule not found"})
		return
	}

	c.Status(http.StatusNoContent)
}

// CreateBulkRules POST /api/mappings/bulk
func (h *MappingRuleHandler) CreateBulkRules(c *gin.Context) {
	var reqs []models.CreateMappingRuleRequest
	if err := c.ShouldBindJSON(&reqs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(reqs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty request array"})
		return
	}

	db := database.GetDB()

	rules := make([]models.MappingRule, len(reqs))
	for i, req := range reqs {
		rules[i] = models.MappingRule{
			ID:                  uuid.New(),
			SourceColumnID:      req.SourceColumnID,
			OntologyPropertyID:  req.OntologyPropertyID,
			TransformExpression: req.TransformExpression,
			IsActive:            true,
			CreatedAt:           time.Now(),
			UpdatedAt:           time.Now(),
		}
	}

	result := db.Create(&rules)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.MappingRuleResponse, len(rules))
	for i, r := range rules {
		items[i] = r.ToResponse()
	}

	c.JSON(http.StatusCreated, gin.H{
		"created": len(rules),
		"items":   items,
	})
}
