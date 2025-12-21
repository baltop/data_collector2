package handlers_test

import (
	"net/http"
	"testing"

	"github.com/data-collector/backend/internal/models"
	"github.com/data-collector/backend/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSourceConnectionHandler_CreateConnection(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "valid postgres connection",
			body: map[string]interface{}{
				"name":          "Test DB",
				"db_type":       "postgres",
				"host":          "localhost",
				"port":          5432,
				"database_name": "testdb",
				"username":      "testuser",
				"password":      "testpass",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid mysql connection",
			body: map[string]interface{}{
				"name":    "MySQL DB",
				"db_type": "mysql",
				"host":    "localhost",
				"port":    3306,
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "missing required field - name",
			body: map[string]interface{}{
				"db_type": "postgres",
				"host":    "localhost",
				"port":    5432,
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing required field - host",
			body: map[string]interface{}{
				"name":    "Test DB",
				"db_type": "postgres",
				"port":    5432,
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid db_type",
			body: map[string]interface{}{
				"name":    "Test DB",
				"db_type": "invalid_type",
				"host":    "localhost",
				"port":    5432,
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := testutil.MakeRequest(router, "POST", "/api/sources", tt.body)
			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusCreated {
				var resp models.SourceConnectionResponse
				err := testutil.ParseResponse(w, &resp)
				require.NoError(t, err)
				assert.NotEmpty(t, resp.ID)
				assert.Equal(t, tt.body["name"], resp.Name)
				assert.Equal(t, tt.body["host"], resp.Host)
			}
		})
	}
}

func TestSourceConnectionHandler_ListConnections(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create some test connections
	connections := []map[string]interface{}{
		{"name": "DB1", "db_type": "postgres", "host": "host1", "port": 5432},
		{"name": "DB2", "db_type": "mysql", "host": "host2", "port": 3306},
		{"name": "DB3", "db_type": "oracle", "host": "host3", "port": 1521},
	}

	for _, conn := range connections {
		w := testutil.MakeRequest(router, "POST", "/api/sources", conn)
		require.Equal(t, http.StatusCreated, w.Code)
	}

	// Test listing
	t.Run("list all connections", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/sources", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.SourceConnectionListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 3, resp.Total)
		assert.Len(t, resp.Items, 3)
	})

	t.Run("list with pagination", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/sources?skip=1&limit=1", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.SourceConnectionListResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, 3, resp.Total) // Total is still 3
		assert.Len(t, resp.Items, 1)   // But only 1 item returned
	})
}

func TestSourceConnectionHandler_GetConnection(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a connection
	createBody := map[string]interface{}{
		"name":        "Test DB",
		"description": "Test description",
		"db_type":     "postgres",
		"host":        "localhost",
		"port":        5432,
	}
	w := testutil.MakeRequest(router, "POST", "/api/sources", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.SourceConnectionResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("get existing connection", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/sources/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.SourceConnectionResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, created.ID, resp.ID)
		assert.Equal(t, "Test DB", resp.Name)
	})

	t.Run("get non-existent connection", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/sources/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("get with invalid UUID", func(t *testing.T) {
		w := testutil.MakeRequest(router, "GET", "/api/sources/invalid-uuid", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestSourceConnectionHandler_UpdateConnection(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a connection
	createBody := map[string]interface{}{
		"name":    "Original Name",
		"db_type": "postgres",
		"host":    "localhost",
		"port":    5432,
	}
	w := testutil.MakeRequest(router, "POST", "/api/sources", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.SourceConnectionResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("update name", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"name": "Updated Name",
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/sources/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.SourceConnectionResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, "Updated Name", resp.Name)
		assert.Equal(t, "localhost", resp.Host) // Unchanged
	})

	t.Run("update multiple fields", func(t *testing.T) {
		updateBody := map[string]interface{}{
			"host": "newhost",
			"port": 5433,
		}
		w := testutil.MakeRequest(router, "PATCH", "/api/sources/"+created.ID.String(), updateBody)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp models.SourceConnectionResponse
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, "newhost", resp.Host)
		assert.Equal(t, 5433, resp.Port)
	})

	t.Run("update non-existent connection", func(t *testing.T) {
		updateBody := map[string]interface{}{"name": "New Name"}
		w := testutil.MakeRequest(router, "PATCH", "/api/sources/00000000-0000-0000-0000-000000000000", updateBody)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestSourceConnectionHandler_DeleteConnection(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a connection
	createBody := map[string]interface{}{
		"name":    "To Delete",
		"db_type": "postgres",
		"host":    "localhost",
		"port":    5432,
	}
	w := testutil.MakeRequest(router, "POST", "/api/sources", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.SourceConnectionResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("delete existing connection", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/sources/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNoContent, w.Code)

		// Verify it's deleted
		w = testutil.MakeRequest(router, "GET", "/api/sources/"+created.ID.String(), nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("delete non-existent connection", func(t *testing.T) {
		w := testutil.MakeRequest(router, "DELETE", "/api/sources/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestSourceConnectionHandler_TestConnection(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)
	router := testutil.SetupTestRouter()

	// Create a connection
	createBody := map[string]interface{}{
		"name":    "Test Connection",
		"db_type": "postgres",
		"host":    "localhost",
		"port":    5432,
	}
	w := testutil.MakeRequest(router, "POST", "/api/sources", createBody)
	require.Equal(t, http.StatusCreated, w.Code)

	var created models.SourceConnectionResponse
	err = testutil.ParseResponse(w, &created)
	require.NoError(t, err)

	t.Run("test connection", func(t *testing.T) {
		w := testutil.MakeRequest(router, "POST", "/api/sources/"+created.ID.String()+"/test", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, true, resp["success"])
	})

	t.Run("test non-existent connection", func(t *testing.T) {
		w := testutil.MakeRequest(router, "POST", "/api/sources/00000000-0000-0000-0000-000000000000/test", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
