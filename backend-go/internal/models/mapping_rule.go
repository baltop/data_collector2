package models

import (
	"time"

	"github.com/google/uuid"
)

type MappingRule struct {
	ID                  uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	SourceColumnID      uuid.UUID `gorm:"type:uuid;not null;index" json:"source_column_id"`
	OntologyPropertyID  uuid.UUID `gorm:"type:uuid;not null;index" json:"ontology_property_id"`
	TransformExpression *string   `gorm:"type:text" json:"transform_expression"`
	IsActive            bool      `gorm:"default:true" json:"is_active"`
	CreatedAt           time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt           time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relations
	SourceColumn     SourceColumn     `gorm:"foreignKey:SourceColumnID" json:"-"`
	OntologyProperty OntologyProperty `gorm:"foreignKey:OntologyPropertyID" json:"-"`
}

func (MappingRule) TableName() string {
	return "mapping_rule"
}

// Request/Response DTOs
type CreateMappingRuleRequest struct {
	SourceColumnID      uuid.UUID `json:"source_column_id" binding:"required"`
	OntologyPropertyID  uuid.UUID `json:"ontology_property_id" binding:"required"`
	TransformExpression *string   `json:"transform_expression"`
}

type UpdateMappingRuleRequest struct {
	TransformExpression *string `json:"transform_expression"`
	IsActive            *bool   `json:"is_active"`
}

type MappingRuleResponse struct {
	ID                  uuid.UUID `json:"id"`
	SourceColumnID      uuid.UUID `json:"source_column_id"`
	OntologyPropertyID  uuid.UUID `json:"ontology_property_id"`
	TransformExpression *string   `json:"transform_expression"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type MappingRuleDetailResponse struct {
	ID                  uuid.UUID                `json:"id"`
	SourceColumn        SourceColumnResponse     `json:"source_column"`
	OntologyProperty    OntologyPropertyResponse `json:"ontology_property"`
	TransformExpression *string                  `json:"transform_expression"`
	IsActive            bool                     `json:"is_active"`
	CreatedAt           time.Time                `json:"created_at"`
	UpdatedAt           time.Time                `json:"updated_at"`
}

type MappingRuleListResponse struct {
	Total int                   `json:"total"`
	Items []MappingRuleResponse `json:"items"`
}

func (m *MappingRule) ToResponse() MappingRuleResponse {
	return MappingRuleResponse{
		ID:                  m.ID,
		SourceColumnID:      m.SourceColumnID,
		OntologyPropertyID:  m.OntologyPropertyID,
		TransformExpression: m.TransformExpression,
		IsActive:            m.IsActive,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}
}

func (m *MappingRule) ToDetailResponse() MappingRuleDetailResponse {
	return MappingRuleDetailResponse{
		ID:                  m.ID,
		SourceColumn:        m.SourceColumn.ToResponse(),
		OntologyProperty:    m.OntologyProperty.ToResponse(),
		TransformExpression: m.TransformExpression,
		IsActive:            m.IsActive,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}
}
