package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type DBType string

const (
	DBTypeOracle   DBType = "oracle"
	DBTypeMySQL    DBType = "mysql"
	DBTypePostgres DBType = "postgres"
	DBTypeMongoDB  DBType = "mongodb"
	DBTypeRestAPI  DBType = "rest_api"
)

// JSONB type for handling PostgreSQL JSONB
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("type assertion to []byte or string failed")
	}

	return json.Unmarshal(bytes, j)
}

type SourceConnection struct {
	ID                uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	Name              string     `gorm:"type:varchar(100);not null" json:"name"`
	Description       *string    `gorm:"type:text" json:"description"`
	DBType            DBType     `gorm:"column:db_type;type:varchar(20);not null" json:"db_type"`
	Host              string     `gorm:"type:varchar(255);not null" json:"host"`
	Port              int        `gorm:"not null" json:"port"`
	DatabaseName      *string    `gorm:"type:varchar(100)" json:"database_name"`
	Username          *string    `gorm:"type:varchar(100)" json:"username"`
	EncryptedPassword *string    `gorm:"type:text" json:"-"`
	AdditionalParams  JSONB      `gorm:"type:jsonb;default:'{}'" json:"additional_params"`
	IsActive          bool       `gorm:"default:true" json:"is_active"`
	LastConnectedAt   *time.Time `json:"last_connected_at"`
	CreatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (SourceConnection) TableName() string {
	return "source_connection"
}

// Request/Response DTOs
type CreateSourceConnectionRequest struct {
	Name             string                 `json:"name" binding:"required,min=1,max=100"`
	Description      *string                `json:"description"`
	DBType           DBType                 `json:"db_type" binding:"required"`
	Host             string                 `json:"host" binding:"required,min=1,max=255"`
	Port             int                    `json:"port" binding:"required,min=1,max=65535"`
	DatabaseName     *string                `json:"database_name"`
	Username         *string                `json:"username"`
	Password         *string                `json:"password"`
	AdditionalParams map[string]interface{} `json:"additional_params"`
}

type UpdateSourceConnectionRequest struct {
	Name             *string                `json:"name"`
	Description      *string                `json:"description"`
	Host             *string                `json:"host"`
	Port             *int                   `json:"port"`
	DatabaseName     *string                `json:"database_name"`
	Username         *string                `json:"username"`
	Password         *string                `json:"password"`
	AdditionalParams map[string]interface{} `json:"additional_params"`
	IsActive         *bool                  `json:"is_active"`
}

type SourceConnectionResponse struct {
	ID               uuid.UUID              `json:"id"`
	Name             string                 `json:"name"`
	Description      *string                `json:"description"`
	DBType           DBType                 `json:"db_type"`
	Host             string                 `json:"host"`
	Port             int                    `json:"port"`
	DatabaseName     *string                `json:"database_name"`
	Username         *string                `json:"username"`
	AdditionalParams map[string]interface{} `json:"additional_params"`
	IsActive         bool                   `json:"is_active"`
	LastConnectedAt  *time.Time             `json:"last_connected_at"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}

type SourceConnectionListResponse struct {
	Total int                        `json:"total"`
	Items []SourceConnectionResponse `json:"items"`
}

func (s *SourceConnection) ToResponse() SourceConnectionResponse {
	return SourceConnectionResponse{
		ID:               s.ID,
		Name:             s.Name,
		Description:      s.Description,
		DBType:           s.DBType,
		Host:             s.Host,
		Port:             s.Port,
		DatabaseName:     s.DatabaseName,
		Username:         s.Username,
		AdditionalParams: s.AdditionalParams,
		IsActive:         s.IsActive,
		LastConnectedAt:  s.LastConnectedAt,
		CreatedAt:        s.CreatedAt,
		UpdatedAt:        s.UpdatedAt,
	}
}
