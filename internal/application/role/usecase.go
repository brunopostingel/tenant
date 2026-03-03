package role

import (
	"context"

	domainRole "github.com/frankillin/accessra-api-go/internal/domain/role"
)

// UseCase defines the application interface
type UseCase interface {
	CreateRole(ctx context.Context, name string) (*domainRole.Role, error)
	FindAll(ctx context.Context) ([]*domainRole.Role, error)
}

type useCaseImpl struct {
	repo domainRole.Repository
}

// NewUseCase creates a new Role use case
func NewUseCase(repo domainRole.Repository) UseCase {
	return &useCaseImpl{repo: repo}
}

func (uc *useCaseImpl) CreateRole(ctx context.Context, name string) (*domainRole.Role, error) {
	role := &domainRole.Role{
		Name: name,
	}

	if err := uc.repo.Create(ctx, role); err != nil {
		return nil, err
	}

	return role, nil
}

func (uc *useCaseImpl) FindAll(ctx context.Context) ([]*domainRole.Role, error) {
	return uc.repo.FindAll(ctx)
}
