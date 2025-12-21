package handlers_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper function to create test source column directly in DB
func createTestSourceColumn(t *testing.T) models.SourceColumn {
	db := database.GetDB()

	// Create source connection first
	conn := models.SourceConnection{
		ID:        uuid.New(),
		Name:      "Test Connection",
		DBType:    models.DBTypePostgres,
		Host:      "localhost",
		Port:      5432,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := db.Create(&conn).Error
	require.NoError(t, err)

	// Create source table
	table := models.SourceTable{
		ID:           uuid.New(),
		ConnectionID: conn.ID,
		SchemaName:   "public",
		Name:         "test_table",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err = db.Create(&table).Error
	require.NoError(t, err)

	// Create source column
	column := models.SourceColumn{
		ID:           uuid.New(),
		TableID:      table.ID,
		ColumnName:   "test_column",
		DataType:     "varchar",
		IsPrimaryKey: false,
		IsNullable:   true,
		OrdinalPos:   1,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err = db.Create(&column).Error
	require.NoError(t, err)

	return column
}

// Helper function to create test ontology property directly in DB
func createTestOntologyProperty(t *testing.T) models.OntologyProperty {
	db := database.GetDB()

	// Create ontology type first
	ontType := models.OntologyType{
		ID:          uuid.New(),
		Name:        "test_type_" + uuid.New().String()[:8],
		DisplayName: "Test Type",
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err := db.Create(&ontType).Error
	require.NoError(t, err)

	// Create ontology property
	prop := models.OntologyProperty{
		ID:           uuid.New(),
		TypeID:       ontType.ID,
		PropertyKey:  "test_property_" + uuid.New().String()[:8],
		DisplayName:  "Test Property",
		DataType:     models.PropertyDataTypeString,
		IsPrimaryKey: false,
		IsRequired:   false,
		IsSearchable: true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err = db.Create(&prop).Error
	require.NoError(t, err)

	return prop
}

func TestMappingRuleHandler_CreateRule(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create test data
	column := createTestSourceColumn(t)
	property := createTestOntologyProperty(t)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "valid mapping rule",
			body: map[string]interface{}{
				"source_column_id":     column.ID.String(),
				"ontology_property_id": property.ID.String(),
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid mapping rule with transform",
			body: map[string]interface{}{
				"source_column_id":     column.ID.String(),
				"ontology_property_id": property.ID.String(),
				"transform_expression": "UPPER(value)",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "missing source_column_id",
			body: map[string]interface{}{
				"ontology_property_id": property.ID.String(),
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing ontology_property_id",
			body: map[string]interface{}{
				"source_column_id": column.ID.String(),
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "non-existent source_column_id",
			body: map[string]interface{}{
				"source_column_id":     "00000000-0000-0000-0000-000000000000",
				"ontology_property_id": property.ID.String(),
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "non-existent ontology_property_id",
			body: map[string]interface{}{
				"source_column_id":     column.ID.String(),
				"ontology_property_id": "00000000-0000-0000-0000-000000000000",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create new test data for each test that needs valid IDs
			if tt.wantStatus == http.StatusCreated {
				column = createTestSourceColumn(t)
				property = createTestOntologyProperty(t)
				if tt.body["source_column_id"] != "00000000-0000-0000-0000-000000000000" {
					tt.body["source_column_id"] = column.ID.String()
				}
				if tt.body["ontology_property_id"] != "00000000-0000-0000-0000-000000000000" {
					tt.body["ontology_property_id"] = property.ID.String()
				}
			}

			w := testutil.MakeRequest(router, "POST", "/api/mappings", tt.body)
			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusCreated {
				var resp models.MappingRuleResponse
				err := testutil.ParseResponse(w, &resp)
				require.NoError(t, err)
				assert.NotEmpty(t, resp.ID)
				assert.True(t, resp.IsActive)
			}
		})
	}
}

func TestMappingRuleHandler_ListRules(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create test data
	column1 := createTestSourceColumn(t)
	property1 := createTestOntologyProperty(t)
	column2 := createTestSourceColumn(t)
	property2 := createTestOntologyProperty(t)

	// Create rules
	rules := []map[string]interface{}{
		{"source_column_id": column1.ID.String(), "ontology_property_id": property1.ID.String()},
		{"source_column_id": column2.ID.String(), "ontology_property_id": property2.ID.String()},
	}

	for _, rule := range rules {
		w := testutil.MakeRequest(router, "POST", "/api/mappings", rule)
		require.Equal(t, http.StatusCreated, w.Code)
	}

	t.Run("list all rules", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/mappings", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.MappingRuleListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 2, resp.Total)
	})

	t.Run("list with property_id filter", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/mappings?property_id="+property1.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.MappingRuleListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 1, resp.Total)
	})

	t.Run("list with column_id filter", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/mappings?column_id="+column1.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.MappingRuleListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 1, resp.Total)
	})
}

func TestMappingRuleHandler_GetRule(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create test data
	column := createTestSourceColumn(t)
	property := createTestOntologyProperty(t)

	// Create a rule
	ruleBody := map[string]interface{}{
		"source_column_id":     column.ID.String(),
		"ontology_property_id": property.ID.String(),
		"transform_expression": "UPPER(value)",
	}
	w := testutil.MakeRequest(router, "POST", "/api/mappings", ruleBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.MappingRuleResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("get existing rule", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/mappings/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.MappingRuleDetailResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, created.ID, resp.ID)
		assert.NotEmpty(t, resp.SourceColumn.ColumnName)
		assert.NotEmpty(t, resp.OntologyProperty.PropertyKey)
	})

	t.Run("get non-existent rule", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/mappings/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestMappingRuleHandler_UpdateRule(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create test data
	column := createTestSourceColumn(t)
	property := createTestOntologyProperty(t)

	// Create a rule
	ruleBody := map[string]interface{}{
		"source_column_id":     column.ID.String(),
		"ontology_property_id": property.ID.String(),
	}
	w := testutil.MakeRequest(router, "POST", "/api/mappings", ruleBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.MappingRuleResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("update transform_expression", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"transform_expression": "LOWER(value)",
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/mappings/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.MappingRuleResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, "LOWER(value)", *resp.TransformExpression)
	})

	t.Run("update is_active", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"is_active": false,
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/mappings/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.MappingRuleResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.False(t, resp.IsActive)
	})

	t.Run("update non-existent rule", func(t *testing.T) {
		updateBody := map[string]interface{}{"is_active": false}
		w := testutil.MakeRequest(router, "PATCH", "/api/mappings/00000000-0000-0000-0000-000000000000", updateBody)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestMappingRuleHandler_DeleteRule(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create test data
	column := createTestSourceColumn(t)
	property := createTestOntologyProperty(t)

	// Create a rule
	ruleBody := map[string]interface{}{
		"source_column_id":     column.ID.String(),
		"ontology_property_id": property.ID.String(),
	}
	w := testutil.MakeRequest(router, "POST", "/api/mappings", ruleBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.MappingRuleResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("delete existing rule", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/mappings/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNoContent, w.Code)

		// Verify it's deleted
		w = testutil.MakeRequest(router, "GET", "/api/mappings/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("delete non-existent rule", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/mappings/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestMappingRuleHandler_CreateBulkRules(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create test data
	column1 := createTestSourceColumn(t)
	property1 := createTestOntologyProperty(t)
	column2 := createTestSourceColumn(t)
	property2 := createTestOntologyProperty(t)

	t.Run("bulk create rules", func(t *testing.T) {
		rules := []map[string]interface{}{
			{"source_column_id": column1.ID.String(), "ontology_property_id": property1.ID.String()},
			{"source_column_id": column2.ID.String(), "ontology_property_id": property2.ID.String()},
		}
		w := testutil.MakeRequest(router, "POST", "/api/mappings/bulk", rules)
		assert.Equal(t, http.StatusCreated, w.Code)

		var resp map[string]interface{}
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, float64(2), resp["created"])
	})

	t.Run("bulk create with empty array", func(t *testing.T) {
		rules := []map[string]interface{}{}
		w := testutil.MakeRequest(router, "POST", "/api/mappings/bulk", rules)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
