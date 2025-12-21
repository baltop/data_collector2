package services

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/data-collector/backend/internal/database"
	"github.com/data-collector/backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

type CrawlerService struct{}

func NewCrawlerService() *CrawlerService {
	return &CrawlerService{}
}

type CrawlResult struct {
	TablesCreated  int `json:"tables_created"`
	TablesUpdated  int `json:"tables_updated"`
	ColumnsCreated int `json:"columns_created"`
	ColumnsUpdated int `json:"columns_updated"`
}

// CrawlSchema crawls the schema of a source connection and stores metadata
func (s *CrawlerService) CrawlSchema(connection *models.SourceConnection) (*CrawlResult, error) {
	switch connection.DBType {
	case models.DBTypePostgres:
		return s.crawlPostgres(connection)
	case models.DBTypeMySQL:
		return s.crawlMySQL(connection)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", connection.DBType)
	}
}

func (s *CrawlerService) buildConnectionString(conn *models.SourceConnection) (string, error) {
	var password string
	if conn.EncryptedPassword != nil && *conn.EncryptedPassword != "" {
		decrypted, err := DecryptPassword(*conn.EncryptedPassword)
		if err != nil {
			return "", fmt.Errorf("failed to decrypt password: %w", err)
		}
		password = decrypted
	}

	dbName := ""
	if conn.DatabaseName != nil {
		dbName = *conn.DatabaseName
	}

	username := ""
	if conn.Username != nil {
		username = *conn.Username
	}

	switch conn.DBType {
	case models.DBTypePostgres:
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			conn.Host, conn.Port, username, password, dbName), nil
	case models.DBTypeMySQL:
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=True&loc=Local",
			username, password, conn.Host, conn.Port, dbName), nil
	default:
		return "", fmt.Errorf("unsupported database type: %s", conn.DBType)
	}
}

func (s *CrawlerService) crawlPostgres(conn *models.SourceConnection) (*CrawlResult, error) {
	connStr, err := s.buildConnectionString(conn)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	result := &CrawlResult{}

	// Query tables
	tableQuery := `
		SELECT
			table_schema,
			table_name,
			obj_description((table_schema || '.' || table_name)::regclass) as comment
		FROM information_schema.tables
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema')
		AND table_type = 'BASE TABLE'
		ORDER BY table_schema, table_name
	`

	rows, err := db.Query(tableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	gormDB := database.GetDB()
	now := time.Now()

	for rows.Next() {
		var schemaName, tableName string
		var comment sql.NullString

		if err := rows.Scan(&schemaName, &tableName, &comment); err != nil {
			continue
		}

		// Check if table already exists
		var existingTable models.SourceTable
		tableResult := gormDB.Where("connection_id = ? AND schema_name = ? AND table_name = ?",
			conn.ID, schemaName, tableName).First(&existingTable)

		var tableID uuid.UUID
		if tableResult.Error != nil {
			// Create new table
			newTable := models.SourceTable{
				ID:           uuid.New(),
				ConnectionID: conn.ID,
				SchemaName:   schemaName,
				Name:         tableName,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if comment.Valid {
				newTable.Comment = &comment.String
			}
			gormDB.Create(&newTable)
			tableID = newTable.ID
			result.TablesCreated++
		} else {
			// Update existing table
			tableID = existingTable.ID
			existingTable.UpdatedAt = now
			if comment.Valid {
				existingTable.Comment = &comment.String
			}
			gormDB.Save(&existingTable)
			result.TablesUpdated++
		}

		// Crawl columns for this table
		colResult, err := s.crawlPostgresColumns(db, gormDB, tableID, schemaName, tableName)
		if err == nil {
			result.ColumnsCreated += colResult.ColumnsCreated
			result.ColumnsUpdated += colResult.ColumnsUpdated
		}
	}

	return result, nil
}

func (s *CrawlerService) crawlPostgresColumns(sourceDB *sql.DB, gormDB *gorm.DB, tableID uuid.UUID, schemaName, tableName string) (*CrawlResult, error) {
	result := &CrawlResult{}

	columnQuery := `
		SELECT
			c.column_name,
			c.data_type,
			c.is_nullable,
			c.ordinal_position,
			pgd.description as comment,
			CASE WHEN pk.column_name IS NOT NULL THEN true ELSE false END as is_pk
		FROM information_schema.columns c
		LEFT JOIN pg_catalog.pg_statio_all_tables st
			ON c.table_schema = st.schemaname AND c.table_name = st.relname
		LEFT JOIN pg_catalog.pg_description pgd
			ON pgd.objoid = st.relid AND pgd.objsubid = c.ordinal_position
		LEFT JOIN (
			SELECT kcu.column_name, kcu.table_schema, kcu.table_name
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON tc.constraint_name = kcu.constraint_name
			WHERE tc.constraint_type = 'PRIMARY KEY'
		) pk ON c.table_schema = pk.table_schema
			AND c.table_name = pk.table_name
			AND c.column_name = pk.column_name
		WHERE c.table_schema = $1 AND c.table_name = $2
		ORDER BY c.ordinal_position
	`

	rows, err := sourceDB.Query(columnQuery, schemaName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now()

	for rows.Next() {
		var columnName, dataType, isNullable string
		var ordinalPos int
		var comment sql.NullString
		var isPK bool

		if err := rows.Scan(&columnName, &dataType, &isNullable, &ordinalPos, &comment, &isPK); err != nil {
			continue
		}

		// Check if column already exists
		var existingCol models.SourceColumn
		colResult := gormDB.Where("table_id = ? AND column_name = ?", tableID, columnName).First(&existingCol)

		if colResult.Error != nil {
			// Create new column
			newCol := models.SourceColumn{
				ID:           uuid.New(),
				TableID:      tableID,
				ColumnName:   columnName,
				DataType:     dataType,
				IsPrimaryKey: isPK,
				IsNullable:   isNullable == "YES",
				OrdinalPos:   ordinalPos,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if comment.Valid {
				newCol.Comment = &comment.String
			}
			gormDB.Create(&newCol)
			result.ColumnsCreated++
		} else {
			// Update existing column
			existingCol.DataType = dataType
			existingCol.IsPrimaryKey = isPK
			existingCol.IsNullable = isNullable == "YES"
			existingCol.OrdinalPos = ordinalPos
			existingCol.UpdatedAt = now
			if comment.Valid {
				existingCol.Comment = &comment.String
			}
			gormDB.Save(&existingCol)
			result.ColumnsUpdated++
		}
	}

	return result, nil
}

func (s *CrawlerService) crawlMySQL(conn *models.SourceConnection) (*CrawlResult, error) {
	connStr, err := s.buildConnectionString(conn)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Force charset just in case
	if _, err := db.Exec("SET NAMES utf8mb4"); err != nil {
		return nil, fmt.Errorf("failed to set charset: %w", err)
	}

	result := &CrawlResult{}

	dbName := ""
	if conn.DatabaseName != nil {
		dbName = *conn.DatabaseName
	}

	// Query tables
	tableQuery := `
		SELECT
			TABLE_NAME,
			TABLE_COMMENT
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = ?
		AND TABLE_TYPE = 'BASE TABLE'
		ORDER BY TABLE_NAME
	`

	rows, err := db.Query(tableQuery, dbName)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	gormDB := database.GetDB()
	now := time.Now()

	for rows.Next() {
		var tableName string
		var comment sql.NullString

		if err := rows.Scan(&tableName, &comment); err != nil {
			continue
		}

		// Check if table already exists
		var existingTable models.SourceTable
		tableResult := gormDB.Where("connection_id = ? AND schema_name = ? AND table_name = ?",
			conn.ID, dbName, tableName).First(&existingTable)

		var tableID uuid.UUID
		if tableResult.Error != nil {
			// Create new table
			newTable := models.SourceTable{
				ID:           uuid.New(),
				ConnectionID: conn.ID,
				SchemaName:   dbName,
				Name:         tableName,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if comment.Valid && comment.String != "" {
				newTable.Comment = &comment.String
			}
			gormDB.Create(&newTable)
			tableID = newTable.ID
			result.TablesCreated++
		} else {
			// Update existing table
			tableID = existingTable.ID
			existingTable.UpdatedAt = now
			if comment.Valid && comment.String != "" {
				existingTable.Comment = &comment.String
			}
			gormDB.Save(&existingTable)
			result.TablesUpdated++
		}

		// Crawl columns for this table
		colResult, err := s.crawlMySQLColumns(db, gormDB, tableID, dbName, tableName)
		if err == nil {
			result.ColumnsCreated += colResult.ColumnsCreated
			result.ColumnsUpdated += colResult.ColumnsUpdated
		}
	}

	return result, nil
}

func (s *CrawlerService) crawlMySQLColumns(sourceDB *sql.DB, gormDB *gorm.DB, tableID uuid.UUID, schemaName, tableName string) (*CrawlResult, error) {
	result := &CrawlResult{}

	columnQuery := `
		SELECT
			COLUMN_NAME,
			DATA_TYPE,
			IS_NULLABLE,
			ORDINAL_POSITION,
			COLUMN_COMMENT,
			COLUMN_KEY
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION
	`

	rows, err := sourceDB.Query(columnQuery, schemaName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now()

	for rows.Next() {
		var columnName, dataType, isNullable, columnKey string
		var ordinalPos int
		var comment sql.NullString

		if err := rows.Scan(&columnName, &dataType, &isNullable, &ordinalPos, &comment, &columnKey); err != nil {
			continue
		}

		isPK := columnKey == "PRI"

		// Check if column already exists
		var existingCol models.SourceColumn
		colResult := gormDB.Where("table_id = ? AND column_name = ?", tableID, columnName).First(&existingCol)

		if colResult.Error != nil {
			// Create new column
			newCol := models.SourceColumn{
				ID:           uuid.New(),
				TableID:      tableID,
				ColumnName:   columnName,
				DataType:     dataType,
				IsPrimaryKey: isPK,
				IsNullable:   isNullable == "YES",
				OrdinalPos:   ordinalPos,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if comment.Valid && comment.String != "" {
				newCol.Comment = &comment.String
			}
			gormDB.Create(&newCol)
			result.ColumnsCreated++
		} else {
			// Update existing column
			existingCol.DataType = dataType
			existingCol.IsPrimaryKey = isPK
			existingCol.IsNullable = isNullable == "YES"
			existingCol.OrdinalPos = ordinalPos
			existingCol.UpdatedAt = now
			if comment.Valid && comment.String != "" {
				existingCol.Comment = &comment.String
			}
			gormDB.Save(&existingCol)
			result.ColumnsUpdated++
		}
	}

	return result, nil
}
