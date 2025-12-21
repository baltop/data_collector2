package services

import (
	"fmt"

	"github.com/data-collector/backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SyncWorker struct {
	db      *gorm.DB
	fetcher SourceFetcher
}

func NewSyncWorker(db *gorm.DB, fetcher SourceFetcher) *SyncWorker {
	return &SyncWorker{
		db:      db,
		fetcher: fetcher,
	}
}

// Run executes the sync process for a given specific Mapping Rules.
func (w *SyncWorker) Run(mappingRuleID uuid.UUID) error {
	// 1. Get Mapping Rule
	var mapping models.MappingRule
	// Use Correct Preload path: SourceColumn -> Table
	if err := w.db.Preload("SourceColumn.Table").Preload("OntologyProperty").First(&mapping, "id = ?", mappingRuleID).Error; err != nil {
		return fmt.Errorf("failed to find mapping rule: %w", err)
	}

	// 2. Get Source Connection
	// Access Table via SourceColumn.Table
	var conn models.SourceConnection
	if err := w.db.First(&conn, "id = ?", mapping.SourceColumn.Table.ConnectionID).Error; err != nil {
		return fmt.Errorf("failed to load connection: %w", err)
	}

	// 3. Construct Query
	// Simple SELECT for now: SELECT {col} FROM {schema}.{table}
	query := fmt.Sprintf("SELECT %s FROM %s.%s LIMIT 10",
		mapping.SourceColumn.ColumnName,
		mapping.SourceColumn.Table.SchemaName,
		mapping.SourceColumn.Table.Name)

	// 4. Fetch Data
	data, err := w.fetcher.Fetch(&conn, query)
	if err != nil {
		return fmt.Errorf("failed to fetch data: %w", err)
	}

	// 5. Transform & Load (Upsert OntologyObjectInstance)
	for _, row := range data {
		val := row[mapping.SourceColumn.ColumnName]

		props := make(map[string]interface{})
		props[mapping.OntologyProperty.PropertyKey] = val

		instance := models.OntologyObjectInstance{
			ID:             uuid.New(),
			OntologyTypeID: mapping.OntologyProperty.TypeID,
			Properties:     props,
		}

		if err := w.db.Create(&instance).Error; err != nil {
			return err
		}
	}

	return nil
}

// fetchSourceData helper is removed as we use SourceFetcher interface now
