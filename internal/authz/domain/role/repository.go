package role

import "context"

type Repository interface {
	// Create a new role in the repository.
	Create(c context.Context, params NewRoleParams) (*Role, error)
	// Delete a role by its ID.
	Delete(c context.Context, roleID string) error
	// Find a role by its ID.
	FindByID(c context.Context, roleID string) (*Role, error)
	//Find a role by its name.
	FindByName(c context.Context, roleName string) (*Role, error)
}
