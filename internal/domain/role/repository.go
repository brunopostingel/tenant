package role

import (
	"context"
)

// Repository describes the persistence interface for Role
type Repository interface {
	Create(ctx context.Context, role *Role) error
	FindAll(ctx context.Context) ([]*Role, error)
}
