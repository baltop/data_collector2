package services

import (
	"database/sql"
	"fmt"

	"github.com/data-collector/backend/internal/models"
	_ "github.com/lib/pq"
)

// SourceFetcher defines how to fetch data from a source.
type SourceFetcher interface {
	Fetch(conn *models.SourceConnection, query string) ([]map[string]interface{}, error)
}

type DefaultSourceFetcher struct{}

func NewDefaultSourceFetcher() *DefaultSourceFetcher {
	return &DefaultSourceFetcher{}
}

func (f *DefaultSourceFetcher) Fetch(conn *models.SourceConnection, query string) ([]map[string]interface{}, error) {
	// 1. Build Connection String
	connStr, err := buildConnectionString(conn)
	if err != nil {
		return nil, err
	}

	// 2. Open Connection
	var driverName string
	switch conn.DBType {
	case models.DBTypePostgres:
		driverName = "postgres"
	case models.DBTypeMySQL:
		driverName = "mysql"
	default:
		return nil, fmt.Errorf("unsupported database type: %s", conn.DBType)
	}

	db, err := sql.Open(driverName, connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	defer db.Close()

	// 3. Execute Query
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	// 4. Parse Rows to Map
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}

	for rows.Next() {
		// Create a slice of interface{} to hold values
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		// Create map
		entry := make(map[string]interface{})
		for i, col := range columns {
			var v interface{}
			val := values[i]

			// Handle byte arrays (common in SQL drivers)
			b, ok := val.([]byte)
			if ok {
				v = string(b)
			} else {
				v = val
			}
			entry[col] = v
		}
		results = append(results, entry)
	}

	return results, nil
}

// Reuse logic from CrawlerService if possible, but distinct function here for now.
func buildConnectionString(conn *models.SourceConnection) (string, error) {
	// Basic implementation for Postgres
	if conn.DBType == models.DBTypePostgres {
		username := "postgres"
		if conn.Username != nil {
			username = *conn.Username
		}

		// Decrypt password
		password := "postgres"
		if conn.EncryptedPassword != nil && *conn.EncryptedPassword != "" {
			decrypted, err := DecryptPassword(*conn.EncryptedPassword)
			if err == nil {
				password = decrypted
			}
		}

		dbname := "postgres"
		if conn.DatabaseName != nil {
			dbname = *conn.DatabaseName
		}

		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			conn.Host, conn.Port, username, password, dbname), nil
	}
	if conn.DBType == models.DBTypeMySQL {
		username := "root"
		if conn.Username != nil {
			username = *conn.Username
		}

		password := ""
		if conn.EncryptedPassword != nil && *conn.EncryptedPassword != "" {
			decrypted, err := DecryptPassword(*conn.EncryptedPassword)
			if err == nil {
				password = decrypted
			}
		}

		dbname := ""
		if conn.DatabaseName != nil {
			dbname = *conn.DatabaseName
		}

		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=True&loc=Local",
			username, password, conn.Host, conn.Port, dbname), nil
	}
	return "", fmt.Errorf("not implemented")
}
