package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/handlers"
	"github.com/data-collector/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupTestDB creates an in-memory SQLite database for testing
func SetupTestDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	// Auto-migrate all models
	err = db.AutoMigrate(
		&models.SourceConnection{},
		&models.SourceTable{},
		&models.SourceColumn{},
		&models.OntologyType{},
		&models.OntologyProperty{},
		&models.MappingRule{},
	)
	if err != nil {
		return nil, err
	}

	// Set the global DB for handlers
	database.DB = db

	return db, nil
}

// SetupTestRouter creates a Gin router for testing
func SetupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	api := r.Group("/api")
	{
		// Source Connections
		sourceHandler := handlers.NewSourceConnectionHandler(&MockSourceFetcher{})
		sources := api.Group("/sources")
		{
			sources.GET("", sourceHandler.ListConnections)
			sources.GET("/:id", sourceHandler.GetConnection)
			sources.POST("", sourceHandler.CreateConnection)
			sources.PATCH("/:id", sourceHandler.UpdateConnection)
			sources.DELETE("/:id", sourceHandler.DeleteConnection)
			sources.POST("/:id/test", sourceHandler.TestConnection)
		}

		// Schema
		schemaHandler := handlers.NewSchemaHandler()
		sources.GET("/:id/tables", schemaHandler.ListTables)

		// Tables
		tables := api.Group("/tables")
		{
			tables.GET("/:id", schemaHandler.GetTable)
			tables.GET("/:id/columns", schemaHandler.ListColumns)
		}

		// Ontology Types
		ontologyTypeHandler := handlers.NewOntologyTypeHandler()
		ontologyTypes := api.Group("/ontology/types")
		{
			ontologyTypes.GET("", ontologyTypeHandler.ListTypes)
			ontologyTypes.GET("/:id", ontologyTypeHandler.GetType)
			ontologyTypes.POST("", ontologyTypeHandler.CreateType)
			ontologyTypes.PATCH("/:id", ontologyTypeHandler.UpdateType)
			ontologyTypes.DELETE("/:id", ontologyTypeHandler.DeleteType)
		}

		// Ontology Properties
		ontologyPropertyHandler := handlers.NewOntologyPropertyHandler()
		ontologyProperties := api.Group("/ontology/properties")
		{
			ontologyProperties.GET("", ontologyPropertyHandler.ListProperties)
			ontologyProperties.GET("/:id", ontologyPropertyHandler.GetProperty)
			ontologyProperties.POST("", ontologyPropertyHandler.CreateProperty)
			ontologyProperties.PATCH("/:id", ontologyPropertyHandler.UpdateProperty)
			ontologyProperties.DELETE("/:id", ontologyPropertyHandler.DeleteProperty)
		}

		// Mapping Rules
		mappingHandler := handlers.NewMappingRuleHandler()
		mappings := api.Group("/mappings")
		{
			mappings.GET("", mappingHandler.ListRules)
			mappings.GET("/:id", mappingHandler.GetRule)
			mappings.POST("", mappingHandler.CreateRule)
			mappings.POST("/bulk", mappingHandler.CreateBulkRules)
			mappings.PATCH("/:id", mappingHandler.UpdateRule)
			mappings.DELETE("/:id", mappingHandler.DeleteRule)
		}
	}

	return r
}

// TestRouter is a type alias for gin.Engine to use in tests
type TestRouter = gin.Engine

// MakeRequest is a helper function to make HTTP requests in tests
func MakeRequest(router *gin.Engine, method, url string, body interface{}) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBytes)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req, _ := http.NewRequest(method, url, reqBody)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ParseResponse parses JSON response into the given struct
func ParseResponse(w *httptest.ResponseRecorder, v interface{}) error {
	return json.Unmarshal(w.Body.Bytes(), v)
}
