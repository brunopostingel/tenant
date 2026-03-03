package tenant

import (
	"time"

	"github.com/frankillin/accessra-api-go/internal/modules/server"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Tenant struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Name      string         `gorm:"type:text;not null" json:"name"`
	Schema    string         `gorm:"type:text;unique;not null" json:"schema_name"`
	ServerID  *uuid.UUID     `gorm:"type:uuid" json:"server_id"`
	Server    *server.Server `gorm:"foreignKey:ServerID" json:"server,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Tenant) TableName() string {
	return "public.tenants"
}
