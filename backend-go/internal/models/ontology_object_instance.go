package models

import (
	"time"

	"github.com/google/uuid"
)

// OntologyObjectInstance represents an instance of an Ontology Type (e.g. specific Aircraft)
// stored in the Metadata Store (PostgreSQL) instead of Elasticsearch.
type OntologyObjectInstance struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	OntologyTypeID uuid.UUID `gorm:"type:uuid;not null;index" json:"ontology_type_id"`
	
	// Properties stores the actual data as JSON.
	// We use the same JSONB type defined in source_connection.go
	Properties     JSONB     `gorm:"type:jsonb" json:"properties"`
	
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relationships
	OntologyType   OntologyType `gorm:"foreignKey:OntologyTypeID" json:"-"`
}

func (OntologyObjectInstance) TableName() string {
	return "ontology_object_instance"
}
