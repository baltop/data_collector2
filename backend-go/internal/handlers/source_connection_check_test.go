package handlers_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/data-collector/backend/internal/handlers"
	"github.com/data-collector/backend/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSourceConnectionHandler_CheckConnection(t *testing.T) {
	_, err := testutil.SetupTestDB()
	require.NoError(t, err)

	// mock success
	mockFetcher := &testutil.MockSourceFetcher{
		Data: []map[string]interface{}{{"result": 1}},
	}
	router := gin.New()
	handler := handlers.NewSourceConnectionHandler(mockFetcher)
	router.POST("/api/sources/check", handler.CheckConnection)

	t.Run("valid connection check", func(t *testing.T) {
		body := map[string]interface{}{
			"name":    "Check DB",
			"db_type": "postgres",
			"host":    "localhost",
			"port":    5432,
		}
		w := testutil.MakeRequest(router, "POST", "/api/sources/check", body)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := testutil.ParseResponse(w, &resp)
		require.NoError(t, err)
		assert.Equal(t, true, resp["success"])
	})

	t.Run("invalid connection check (fetcher error)", func(t *testing.T) {
		mockFetcher.Err = fmt.Errorf("connection refused")

		body := map[string]interface{}{
			"name":    "Fail DB",
			"db_type": "postgres",
			"host":    "badhost",
			"port":    5432,
		}
		w := testutil.MakeRequest(router, "POST", "/api/sources/check", body)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
