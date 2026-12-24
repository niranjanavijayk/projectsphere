package service // Part of the "service" package

// Imports
import (
	entuser "projectsphere/ent/user"
	"projectsphere/internal/repository"
)

// Actor is "who is calling", built by the handler from the verified JWT.
// TenantID is never read from the request body, query or URL.
type Actor struct {
	UserID   int          // Field: user ID
	Role     entuser.Role // Field: role
	TenantID int          // Field: tenant ID
}

// Is org admin
func (a Actor) IsOrgAdmin() bool { return a.Role == entuser.RoleOrgAdmin }

// ListOptions is the paging/search/sort input shared by all list endpoints.
type ListOptions = repository.ListOptions
