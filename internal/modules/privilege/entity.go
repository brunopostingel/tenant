package privilege

import (
	"time"

	"github.com/frankillin/accessra-api-go/internal/modules/resource"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserPrivilegeMatrix struct {
	ID         uuid.UUID          `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	RoleID     uuid.UUID          `gorm:"type:uuid;not null;index" json:"role_id"`
	ResourceID uuid.UUID          `gorm:"type:uuid;not null;index" json:"resource_id"`
	
	// Virtual field for response, not stored in Tenant DB (stored in Management DB)
	Resource   *resource.Resource `gorm:"-" json:"resource,omitempty"`

	Create     bool               `gorm:"default:false" json:"create"`
	Edit       bool               `gorm:"default:false" json:"edit"` // Read? In JS it was 'edit' but often 'read' is implied or separate. 
	Update     bool               `gorm:"default:false" json:"update"`
	Delete     bool               `gorm:"default:false" json:"delete"`
	
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
	DeletedAt  gorm.DeletedAt     `gorm:"index" json:"-"`
}

type CreatePrivilegeRequest struct {
	RoleID     string `json:"role_id" validate:"required"`
	ResourceID string `json:"resource_id" validate:"required"`
	Create     bool   `json:"create"`
	Edit       bool   `json:"edit"`
	Update     bool   `json:"update"`
	Delete     bool   `json:"delete"`
}

type UpdatePrivilegeRequest struct {
	Create bool `json:"create"`
	Edit   bool `json:"edit"`
	Update bool `json:"update"`
	Delete bool `json:"delete"`
}
