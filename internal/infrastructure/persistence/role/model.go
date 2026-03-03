package role

import (
	"time"

	domainRole "github.com/frankillin/accessra-api-go/internal/domain/role"
	"github.com/google/uuid"
)

// Role represents the GORM model for the database
type Role struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name      string    `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Deleted   bool `gorm:"index;default:false"`
}

// ToEntity converts a database model to a domain entity
func (m *Role) ToEntity() *domainRole.Role {
	return &domainRole.Role{
		ID:        m.ID,
		Name:      m.Name,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		Deleted:   m.Deleted,
	}
}

// FromEntity converts a domain entity to a database model
func FromEntity(e *domainRole.Role) *Role {
	return &Role{
		ID:        e.ID,
		Name:      e.Name,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		Deleted:   e.Deleted,
	}
}
