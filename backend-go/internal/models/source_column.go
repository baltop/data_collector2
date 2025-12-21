package models

import (
	"time"

	"github.com/google/uuid"
)

type SourceColumn struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	TableID      uuid.UUID `gorm:"type:uuid;not null;index" json:"table_id"`
	ColumnName   string    `gorm:"type:varchar(255);not null" json:"column_name"`
	DataType     string    `gorm:"type:varchar(100);not null" json:"data_type"`
	IsPrimaryKey bool      `gorm:"default:false" json:"is_primary_key"`
	IsNullable   bool      `gorm:"default:true" json:"is_nullable"`
	Comment      *string   `gorm:"type:text" json:"comment"`
	OrdinalPos   int       `gorm:"column:ordinal_position;default:0" json:"ordinal_position"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relations
	Table SourceTable `gorm:"foreignKey:TableID" json:"-"`
}

func (SourceColumn) TableName() string {
	return "source_column"
}

// Request/Response DTOs
type SourceColumnResponse struct {
	ID           uuid.UUID `json:"id"`
	TableID      uuid.UUID `json:"table_id"`
	ColumnName   string    `json:"column_name"`
	DataType     string    `json:"data_type"`
	IsPrimaryKey bool      `json:"is_primary_key"`
	IsNullable   bool      `json:"is_nullable"`
	Comment      *string   `json:"comment"`
	OrdinalPos   int       `json:"ordinal_position"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (s *SourceColumn) ToResponse() SourceColumnResponse {
	return SourceColumnResponse{
		ID:           s.ID,
		TableID:      s.TableID,
		ColumnName:   s.ColumnName,
		DataType:     s.DataType,
		IsPrimaryKey: s.IsPrimaryKey,
		IsNullable:   s.IsNullable,
		Comment:      s.Comment,
		OrdinalPos:   s.OrdinalPos,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}
