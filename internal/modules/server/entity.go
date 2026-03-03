package server

import (
	"time"

	"github.com/frankillin/accessra-api-go/internal/db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Server struct {
	ID        uuid.UUID         `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Name      string            `gorm:"type:text;not null" json:"name"`
	DBConfig  db.DatabaseConfig `gorm:"type:jsonb;serializer:json" json:"db_config"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	DeletedAt gorm.DeletedAt    `gorm:"index" json:"-"`
}

func (Server) TableName() string {
	return "public.servers"
}
