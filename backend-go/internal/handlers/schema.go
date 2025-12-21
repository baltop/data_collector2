package handlers

import (
	"net/http"
	"strconv"

	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SchemaHandler struct {
	crawler *services.CrawlerService
}

func NewSchemaHandler() *SchemaHandler {
	return &SchemaHandler{
		crawler: services.NewCrawlerService(),
	}
}

// CrawlSchema POST /api/sources/:id/crawl
func (h *SchemaHandler) CrawlSchema(c *gin.Context) {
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

	crawlResult, err := h.crawler.CrawlSchema(&connection)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"message":         "Schema crawled successfully",
		"tables_created":  crawlResult.TablesCreated,
		"tables_updated":  crawlResult.TablesUpdated,
		"columns_created": crawlResult.ColumnsCreated,
		"columns_updated": crawlResult.ColumnsUpdated,
	})
}

// ListTables GET /api/sources/:id/tables
func (h *SchemaHandler) ListTables(c *gin.Context) {
	idStr := c.Param("id")
	connectionID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	db := database.GetDB()

	var total int64
	db.Model(&models.SourceTable{}).Where("connection_id = ?", connectionID).Count(&total)

	var tables []models.SourceTable
	result := db.Preload("Columns").Where("connection_id = ?", connectionID).
		Order("schema_name ASC, table_name ASC").
		Offset(skip).Limit(limit).Find(&tables)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.SourceTableResponse, len(tables))
	for i, t := range tables {
		items[i] = t.ToResponse()
	}

	c.JSON(http.StatusOK, models.SourceTableListResponse{
		Total: int(total),
		Items: items,
	})
}

// GetTable GET /api/tables/:id
func (h *SchemaHandler) GetTable(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var table models.SourceTable
	result := db.Preload("Columns").First(&table, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Table not found"})
		return
	}

	c.JSON(http.StatusOK, table.ToResponse())
}

// ListColumns GET /api/tables/:id/columns
func (h *SchemaHandler) ListColumns(c *gin.Context) {
	idStr := c.Param("id")
	tableID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	db := database.GetDB()

	var columns []models.SourceColumn
	result := db.Where("table_id = ?", tableID).Order("ordinal_position ASC").Find(&columns)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	items := make([]models.SourceColumnResponse, len(columns))
	for i, col := range columns {
		items[i] = col.ToResponse()
	}

	c.JSON(http.StatusOK, gin.H{
		"total": len(items),
		"items": items,
	})
}
