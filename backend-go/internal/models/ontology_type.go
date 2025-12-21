package models

import (
	"time"

	"github.com/google/uuid"
)

type OntologyType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"name"`
	DisplayName string    `gorm:"type:varchar(200);not null" json:"display_name"`
	Description *string   `gorm:"type:text" json:"description"`
	IconName    *string   `gorm:"type:varchar(50)" json:"icon_name"`
	Color       *string   `gorm:"type:varchar(20)" json:"color"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relations
	Properties []OntologyProperty `gorm:"foreignKey:TypeID" json:"properties,omitempty"`
}

func (OntologyType) TableName() string {
	return "ontology_type"
}

// Request/Response DTOs
type CreateOntologyTypeRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=100"`
	DisplayName string  `json:"display_name" binding:"required,min=1,max=200"`
	Description *string `json:"description"`
	IconName    *string `json:"icon_name"`
	Color       *string `json:"color"`
}

type UpdateOntologyTypeRequest struct {
	Name        *string `json:"name"`
	DisplayName *string `json:"display_name"`
	Description *string `json:"description"`
	IconName    *string `json:"icon_name"`
	Color       *string `json:"color"`
	IsActive    *bool   `json:"is_active"`
}

type OntologyTypeResponse struct {
	ID          uuid.UUID                  `json:"id"`
	Name        string                     `json:"name"`
	DisplayName string                     `json:"display_name"`
	Description *string                    `json:"description"`
	IconName    *string                    `json:"icon_name"`
	Color       *string                    `json:"color"`
	IsActive    bool                       `json:"is_active"`
	Properties  []OntologyPropertyResponse `json:"properties,omitempty"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at"`
}

type OntologyTypeListResponse struct {
	Total int                    `json:"total"`
	Items []OntologyTypeResponse `json:"items"`
}

func (o *OntologyType) ToResponse() OntologyTypeResponse {
	properties := make([]OntologyPropertyResponse, len(o.Properties))
	for i, prop := range o.Properties {
		properties[i] = prop.ToResponse()
	}

	return OntologyTypeResponse{
		ID:          o.ID,
		Name:        o.Name,
		DisplayName: o.DisplayName,
		Description: o.Description,
		IconName:    o.IconName,
		Color:       o.Color,
		IsActive:    o.IsActive,
		Properties:  properties,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
	}
}
