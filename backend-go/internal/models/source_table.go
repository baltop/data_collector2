package models

import (
	"time"

	"github.com/google/uuid"
)

type SourceTable struct {
	ID           uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	ConnectionID uuid.UUID  `gorm:"type:uuid;not null;index" json:"connection_id"`
	SchemaName   string     `gorm:"type:varchar(100)" json:"schema_name"`
	Name         string     `gorm:"column:table_name;type:varchar(255);not null" json:"table_name"`
	Comment      *string    `gorm:"type:text" json:"comment"`
	RowCount     *int64     `json:"row_count"`
	CreatedAt    time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relations
	Connection SourceConnection `gorm:"foreignKey:ConnectionID" json:"-"`
	Columns    []SourceColumn   `gorm:"foreignKey:TableID" json:"columns,omitempty"`
}

func (SourceTable) TableName() string {
	return "source_table"
}

// Request/Response DTOs
type SourceTableResponse struct {
	ID           uuid.UUID              `json:"id"`
	ConnectionID uuid.UUID              `json:"connection_id"`
	SchemaName   string                 `json:"schema_name"`
	TableName    string                 `json:"table_name"`
	Comment      *string                `json:"comment"`
	RowCount     *int64                 `json:"row_count"`
	Columns      []SourceColumnResponse `json:"columns,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

type SourceTableListResponse struct {
	Total int                   `json:"total"`
	Items []SourceTableResponse `json:"items"`
}

func (s *SourceTable) ToResponse() SourceTableResponse {
	columns := make([]SourceColumnResponse, len(s.Columns))
	for i, col := range s.Columns {
		columns[i] = col.ToResponse()
	}

	return SourceTableResponse{
		ID:           s.ID,
		ConnectionID: s.ConnectionID,
		SchemaName:   s.SchemaName,
		TableName:    s.Name,
		Comment:      s.Comment,
		RowCount:     s.RowCount,
		Columns:      columns,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}
