package role

// CreateRoleRequest represents the payload for creating a role
type CreateRoleRequest struct {
	Name string `json:"name" binding:"required"`
}
