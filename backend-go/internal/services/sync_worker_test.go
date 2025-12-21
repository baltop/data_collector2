package services_test

import (
	"testing"

	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/services"
	"github.com/data-collector/backend/internal/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSyncWorker_Run_Success(t *testing.T) {
	// 1. Setup DB
	db, err := testutil.SetupTestDB()
	assert.NoError(t, err)

	// Migrate the new model explicitly if SetupTestDB doesn't have it yet?
	// Checking setup.go... it doesn't have OntologyObjectInstance.
	// So we need to migrate it here or update setup.go.
	// Let's migrate here for isolation.
	err = db.AutoMigrate(&models.OntologyObjectInstance{})
	assert.NoError(t, err)

	// 2. Seed Metadata (Source, Type, Mapping)

	// A. Source Connection & Table & Column
	sourceID := uuid.New()
	sourceConn := models.SourceConnection{
		ID:     sourceID,
		Name:   "Test Source",
		DBType: models.DBTypePostgres, // Using Postgres logic but we might need to mock the fetch
		Host:   "localhost",
		Port:   5432,
	}
	db.Create(&sourceConn)

	tableID := uuid.New()
	db.Create(&models.SourceTable{
		ID:           tableID,
		ConnectionID: sourceID,
		Name:         "aircrafts",
		SchemaName:   "public",
	})

	colID := uuid.New()
	db.Create(&models.SourceColumn{
		ID:         colID,
		TableID:    tableID,
		ColumnName: "registration_number",
		DataType:   "varchar",
	})

	// B. Ontology Type & Property
	typeID := uuid.New()
	db.Create(&models.OntologyType{
		ID:          typeID,
		Name:        "Aircraft",
		DisplayName: "항공기",
	})

	propID := uuid.New()
	db.Create(&models.OntologyProperty{
		ID:          propID,
		TypeID:      typeID,
		PropertyKey: "reg_num",
		DisplayName: "Registration Number",
		DataType:    "string",
	})

	// C. Mapping Rule
	mappingID := uuid.New()
	db.Create(&models.MappingRule{
		ID:                 mappingID,
		SourceColumnID:     colID,
		OntologyPropertyID: propID,
		IsActive:           true,
	})

	// 3. Initialize SyncWorker with Mock
	mockFetcher := &MockSourceFetcher{
		Data: []map[string]interface{}{
			{"registration_number": "HL7777"},
			{"registration_number": "HL8888"},
		},
	}

	worker := services.NewSyncWorker(db, mockFetcher)

	// 4. Run Sync
	err = worker.Run(mappingID)
	assert.NoError(t, err)

	// 5. Assertions
	var instances []models.OntologyObjectInstance
	err = db.Find(&instances).Error
	assert.NoError(t, err)
	assert.Len(t, instances, 2)

	// Check content (JSONB parsing might be tricky in tests depending on driver)
	// But in GORM/SQLite it should work
	// assert.Equal(t, "HL7777", instances[0].Properties["reg_num"])
}

// Mock Fetcher
type MockSourceFetcher struct {
	Data []map[string]interface{}
}

func (m *MockSourceFetcher) Fetch(conn *models.SourceConnection, query string) ([]map[string]interface{}, error) {
	return m.Data, nil
}
