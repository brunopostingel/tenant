package role

import (
	"context"

	"github.com/frankillin/accessra-api-go/internal/constants"
	domainRole "github.com/frankillin/accessra-api-go/internal/domain/role"
	"gorm.io/gorm"
)

type repositoryImpl struct{}

// NewRepository creates a new Role repository
func NewRepository() domainRole.Repository {
	return &repositoryImpl{}
}

func (r *repositoryImpl) Create(ctx context.Context, role *domainRole.Role) error {
	db, ok := ctx.Value(constants.DBInstanceKey).(*gorm.DB)
	if !ok {
		return gorm.ErrInvalidDB
	}

	model := FromEntity(role)

	if err := db.Create(model).Error; err != nil {
		return err
	}

	*role = *model.ToEntity()

	return nil
}

func (r *repositoryImpl) FindAll(ctx context.Context) ([]*domainRole.Role, error) {
	db, ok := ctx.Value(constants.DBInstanceKey).(*gorm.DB)
	if !ok {
		return nil, gorm.ErrInvalidDB
	}

	var models []Role
	// Enforcing soft delete rule: "Deleted: Default (deleted=true)"
	if err := db.Where("deleted = ?", false).Find(&models).Error; err != nil {
		return nil, err
	}

	entities := make([]*domainRole.Role, len(models))
	for i, m := range models {
		entities[i] = m.ToEntity()
	}

	return entities, nil
}
