package main

import (
	"log"

	"github.com/data-collector/backend/internal/config"
	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/handlers"
	"github.com/data-collector/backend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	if err := database.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run auto-migration
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// Root endpoints
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"name":    "O-OS API",
			"version": "0.1.0",
			"status":  "running",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	// API routes
	api := r.Group("/api")
	{
		// Source Connections
		sourceHandler := handlers.NewSourceConnectionHandler(services.NewDefaultSourceFetcher())
		sources := api.Group("/sources")
		{
			sources.GET("", sourceHandler.ListConnections)
			sources.GET("/:id", sourceHandler.GetConnection)
			sources.POST("", sourceHandler.CreateConnection)
			sources.PATCH("/:id", sourceHandler.UpdateConnection)
			sources.DELETE("/:id", sourceHandler.DeleteConnection)
			sources.POST("/:id/test", sourceHandler.TestConnection)
			sources.POST("/check", sourceHandler.CheckConnection)
		}

		// Schema Crawler
		schemaHandler := handlers.NewSchemaHandler()
		sources.POST("/:id/crawl", schemaHandler.CrawlSchema)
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

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
