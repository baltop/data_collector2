package handlers_test

import (
	"net/http"
	"testing"

	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOntologyTypeHandler_CreateType(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "valid type",
			body: map[string]interface{}{
				"name":         "aircraft",
				"display_name": "Aircraft",
				"description":  "An aircraft object type",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid type with optional fields",
			body: map[string]interface{}{
				"name":         "factory",
				"display_name": "Factory",
				"description":  "A factory object type",
				"icon_name":    "factory",
				"color":        "#FF5733",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "missing required field - name",
			body: map[string]interface{}{
				"display_name": "Test Type",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing required field - display_name",
			body: map[string]interface{}{
				"name": "test_type",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := testutil.MakeRequest(router, "POST", "/api/ontology/types", tt.body)
			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusCreated {
				var resp models.OntologyTypeResponse
				err := testutil.ParseResponse(w, &resp)
				require.NoError(t, err)
				assert.NotEmpty(t, resp.ID)
				assert.Equal(t, tt.body["name"], resp.Name)
				assert.Equal(t, tt.body["display_name"], resp.DisplayName)
				assert.True(t, resp.IsActive)
			}
		})
	}
}

func TestOntologyTypeHandler_ListTypes(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create some test types
	types := []map[string]interface{}{
		{"name": "aircraft", "display_name": "Aircraft"},
		{"name": "factory", "display_name": "Factory"},
		{"name": "employee", "display_name": "Employee"},
	}

	for _, typ := range types {
		w := testutil.MakeRequest(router, "POST", "/api/ontology/types", typ)
		require.Equal(t, http.StatusCreated, w.Code)
	}

	t.Run("list all types", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/types", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyTypeListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 3, resp.Total)
		assert.Len(t, resp.Items, 3)
	})

	t.Run("list with pagination", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/types?skip=1&limit=2", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyTypeListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 3, resp.Total)
		assert.Len(t, resp.Items, 2)
	})
}

func TestOntologyTypeHandler_GetType(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	createBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
		"description":  "Aircraft type",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("get existing type", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/types/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyTypeResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, created.ID, resp.ID)
		assert.Equal(t, "aircraft", resp.Name)
	})

	t.Run("get non-existent type", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/types/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("get with invalid UUID", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/ontology/types/invalid-uuid", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestOntologyTypeHandler_UpdateType(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	createBody := map[string]interface{}{
		"name":         "aircraft",
		"display_name": "Aircraft",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("update display_name", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"display_name": "Updated Aircraft",
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/ontology/types/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyTypeResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, "Updated Aircraft", resp.DisplayName)
		assert.Equal(t, "aircraft", resp.Name) // Unchanged
	})

	t.Run("update is_active", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"is_active": false,
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/ontology/types/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.OntologyTypeResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.False(t, resp.IsActive)
	})

	t.Run("update non-existent type", func(t *testing.T) {
		updateBody := map[string]interface{}{"display_name": "New Name"}
		w := testutil.MakeRequest(router, "PATCH", "/api/ontology/types/00000000-0000-0000-0000-000000000000", updateBody)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestOntologyTypeHandler_DeleteType(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a type
	createBody := map[string]interface{}{
		"name":         "to_delete",
		"display_name": "To Delete",
	}
	w := testutil.MakeRequest(router, "POST", "/api/ontology/types", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.OntologyTypeResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("delete existing type", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/ontology/types/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNoContent, w.Code)

		// Verify it's deleted
		w = testutil.MakeRequest(router, "GET", "/api/ontology/types/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("delete non-existent type", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/ontology/types/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
