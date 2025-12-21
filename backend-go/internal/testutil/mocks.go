package testutil

import (
	"github.com/data-collector/backend/internal/models"
)

type MockSourceFetcher struct {
	Data []map[string]interface{}
	Err  error
}

func (m *MockSourceFetcher) Fetch(conn *models.SourceConnection, query string) ([]map[string]interface{}, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.Data, nil
}
