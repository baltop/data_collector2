package models

import (
	"time"

	"github.com/google/uuid"
)

type PropertyDataType string

const (
	PropertyDataTypeString   PropertyDataType = "string"
	PropertyDataTypeInteger  PropertyDataType = "integer"
	PropertyDataTypeFloat    PropertyDataType = "float"
	PropertyDataTypeBoolean  PropertyDataType = "boolean"
	PropertyDataTypeDate     PropertyDataType = "date"
	PropertyDataTypeDatetime PropertyDataType = "datetime"
	PropertyDataTypeJSON     PropertyDataType = "json"
)

type OntologyProperty struct {
	ID           uuid.UUID        `gorm:"type:uuid;primary_key" json:"id"`
	TypeID       uuid.UUID        `gorm:"type:uuid;not null;index" json:"type_id"`
	PropertyKey  string           `gorm:"type:varchar(100);not null" json:"property_key"`
	DisplayName  string           `gorm:"type:varchar(200);not null" json:"display_name"`
	DataType     PropertyDataType `gorm:"type:varchar(20);not null;default:'string'" json:"data_type"`
	IsPrimaryKey bool             `gorm:"default:false" json:"is_primary_key"`
	IsRequired   bool             `gorm:"default:false" json:"is_required"`
	IsSearchable bool             `gorm:"default:true" json:"is_searchable"`
	Description  *string          `gorm:"type:text" json:"description"`
	DefaultValue *string          `gorm:"type:text" json:"default_value"`
	OrdinalPos   int              `gorm:"column:ordinal_position;default:0" json:"ordinal_position"`
	CreatedAt    time.Time        `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time        `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relations
	Type OntologyType `gorm:"foreignKey:TypeID" json:"-"`
}

func (OntologyProperty) TableName() string {
	return "ontology_property"
}

// Request/Response DTOs
type CreateOntologyPropertyRequest struct {
	TypeID       uuid.UUID        `json:"type_id" binding:"required"`
	PropertyKey  string           `json:"property_key" binding:"required,min=1,max=100"`
	DisplayName  string           `json:"display_name" binding:"required,min=1,max=200"`
	DataType     PropertyDataType `json:"data_type" binding:"required"`
	IsPrimaryKey bool             `json:"is_primary_key"`
	IsRequired   bool             `json:"is_required"`
	IsSearchable bool             `json:"is_searchable"`
	Description  *string          `json:"description"`
	DefaultValue *string          `json:"default_value"`
	OrdinalPos   int              `json:"ordinal_position"`
}

type UpdateOntologyPropertyRequest struct {
	PropertyKey  *string           `json:"property_key"`
	DisplayName  *string           `json:"display_name"`
	DataType     *PropertyDataType `json:"data_type"`
	IsPrimaryKey *bool             `json:"is_primary_key"`
	IsRequired   *bool             `json:"is_required"`
	IsSearchable *bool             `json:"is_searchable"`
	Description  *string           `json:"description"`
	DefaultValue *string           `json:"default_value"`
	OrdinalPos   *int              `json:"ordinal_position"`
}

type OntologyPropertyResponse struct {
	ID           uuid.UUID        `json:"id"`
	TypeID       uuid.UUID        `json:"type_id"`
	PropertyKey  string           `json:"property_key"`
	DisplayName  string           `json:"display_name"`
	DataType     PropertyDataType `json:"data_type"`
	IsPrimaryKey bool             `json:"is_primary_key"`
	IsRequired   bool             `json:"is_required"`
	IsSearchable bool             `json:"is_searchable"`
	Description  *string          `json:"description"`
	DefaultValue *string          `json:"default_value"`
	OrdinalPos   int              `json:"ordinal_position"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

type OntologyPropertyListResponse struct {
	Total int                        `json:"total"`
	Items []OntologyPropertyResponse `json:"items"`
}

func (o *OntologyProperty) ToResponse() OntologyPropertyResponse {
	return OntologyPropertyResponse{
		ID:           o.ID,
		TypeID:       o.TypeID,
		PropertyKey:  o.PropertyKey,
		DisplayName:  o.DisplayName,
		DataType:     o.DataType,
		IsPrimaryKey: o.IsPrimaryKey,
		IsRequired:   o.IsRequired,
		IsSearchable: o.IsSearchable,
		Description:  o.Description,
		DefaultValue: o.DefaultValue,
		OrdinalPos:   o.OrdinalPos,
		CreatedAt:    o.CreatedAt,
		UpdatedAt:    o.UpdatedAt,
	}
}
