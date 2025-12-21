package handlers_test

import (
	"net/http"
	"testing"

	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOntologyPropertyHandler_CreateProperty(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type first
	typeBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", typeBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var ontologyType models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &ontologyType)
	require.NoError(t, err)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "valid property - string type",
			body: map[string]interface{}{
				"type_id":      ontologyType.ID.String(),
				"property_key": "registration_number",
				"display_name": "Registration Number",
				"data_type":    "string",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid property - integer type with primary key",
			body: map[string]interface{}{
				"type_id":        ontologyType.ID.String(),
				"property_key":   "aircraft_id",
				"display_name":   "Aircraft ID",
				"data_type":      "integer",
				"is_primary_key": true,
				"is_required":    true,
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid property - datetime type",
			body: map[string]interface{}{
				"type_id":      ontologyType.ID.String(),
				"property_key": "last_inspection",
				"display_name": "Last Inspection Date",
				"data_type":    "datetime",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "missing type_id",
			body: map[string]interface{}{
				"property_key": "test_prop",
				"display_name": "Test Property",
				"data_type":    "string",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing property_key",
			body: map[string]interface{}{
				"type_id":      ontologyType.ID.String(),
				"display_name": "Test Property",
				"data_type":    "string",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid data_type",
			body: map[string]interface{}{
				"type_id":      ontologyType.ID.String(),
				"property_key": "test_prop",
				"display_name": "Test Property",
				"data_type":    "invalid_type",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "non-existent type_id",
			body: map[string]interface{}{
				"type_id":      "00000000-0000-0000-0000-000000000000",
				"property_key": "test_prop",
				"display_name": "Test Property",
				"data_type":    "string",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := testutil.MakeRequest(router, "POST", "/api/ontology/properties", tt.body)
			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusCreated {
				var resp models.OntologyPropertyResponse
				err := testutil.ParseResponse(w, &resp)
				require.NoError(t, err)
				assert.NotEmpty(t, resp.ID)
				assert.Equal(t, tt.body["property_key"], resp.PropertyKey)
				assert.Equal(t, tt.body["display_name"], resp.DisplayName)
			}
		})
	}
}

func TestOntologyPropertyHandler_ListProperties(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	typeBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", typeBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var ontologyType models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &ontologyType)
	require.NoError(t, err)

	// Create another type
	typeBody2 := map[string]interface{}{
		"name":         "factory",
		"display_name": "Factory",
	}
	w = testutil.MakeRequest(router, "POST", "/api/ontology/types", typeBody2)
	require.Equal(t, http.StatusCreated, w.Code)

	var ontologyType2 models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &ontologyType2)
	require.NoError(t, err)

	// Create properties
	properties := []map[string]interface{}{
		{"type_id": ontologyType.ID.String(), "property_key": "prop1", "display_name": "Property 1", "data_type": "string"},
		{"type_id": ontologyType.ID.String(), "property_key": "prop2", "display_name": "Property 2", "data_type": "integer"},
		{"type_id": ontologyType2.ID.String(), "property_key": "prop3", "display_name": "Property 3", "data_type": "string"},
	}

	for _, prop := range properties {
		w := testutil.MakeRequest(router, "POST", "/api/ontology/properties", prop)
		require.Equal(t, http.StatusCreated, w.Code)
	}

	t.Run("list all properties", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/properties", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyPropertyListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 3, resp.Total)
	})

	t.Run("list properties by type_id", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/properties?type_id="+ontologyType.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyPropertyListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 2, resp.Total)
	})
}

func TestOntologyPropertyHandler_GetProperty(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	typeBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", typeBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var ontologyType models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &ontologyType)
	require.NoError(t, err)

	// Create a property
	propBody := map[string]interface{}{
		"type_id":      ontologyType.ID.String(),
		"property_key": "registration",
		"display_name": "Registration",
		"data_type":    "string",
	}
	w = testutil.MakeRequest(router, "POST", "/api/ontology/properties", propBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.OntologyPropertyResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("get existing property", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/properties/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyPropertyResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, created.ID, resp.ID)
		assert.Equal(t, "registration", resp.PropertyKey)
	})

	t.Run("get non-existent property", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/properties/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestOntologyPropertyHandler_UpdateProperty(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	typeBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", typeBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var ontologyType models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &ontologyType)
	require.NoError(t, err)

	// Create a property
	propBody := map[string]interface{}{
		"type_id":      ontologyType.ID.String(),
		"property_key": "registration",
		"display_name": "Registration",
		"data_type":    "string",
	}
	w = testutil.MakeRequest(router, "POST", "/api/ontology/properties", propBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.OntologyPropertyResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("update display_name", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"display_name": "Updated Registration",
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/ontology/properties/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyPropertyResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, "Updated Registration", resp.DisplayName)
	})

	t.Run("update is_required", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"is_required": true,
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/ontology/properties/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyPropertyResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.True(t, resp.IsRequired)
	})
}

func TestOntologyPropertyHandler_DeleteProperty(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	typeBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", typeBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var ontologyType models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &ontologyType)
	require.NoError(t, err)

	// Create a property
	propBody := map[string]interface{}{
		"type_id":      ontologyType.ID.String(),
		"property_key": "to_delete",
		"display_name": "To Delete",
		"data_type":    "string",
	}
	w = testutil.MakeRequest(router, "POST", "/api/ontology/properties", propBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.OntologyPropertyResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("delete existing property", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/ontology/properties/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNoContent, w.Code)

		// Verify it's deleted
		w = testutil.MakeRequest(router, "GET", "/api/ontology/properties/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("delete non-existent property", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/ontology/properties/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
