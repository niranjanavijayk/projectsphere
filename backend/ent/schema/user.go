package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// User is a person who can log in. Super admins have no tenant (tenant_id is NULL).
type User struct{ ent.Schema }

func (User) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TimeMixin{}}
}

func (User) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column tenant_id (Int)
		field.Int("tenant_id").Optional().Nillable(),

		// Column name (String)
		field.String("name").NotEmpty().MaxLen(150),
		// Email is unique across the whole platform because the login page has no tenant field.
		field.String("email").NotEmpty().MaxLen(254),

		// Column password_hash (String)
		field.String("password_hash").Sensitive(),

		// Column role (Enum)
		field.Enum("role").Values("super_admin", "org_admin", "project_manager", "team_member"),

		// Column is_active (Bool)
		field.Bool("is_active").Default(true),
	}
}

func (User) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: tenant
		edge.To("tenant", Tenant.Type).Field("tenant_id").Unique(),
	}
}

func (User) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("email").Unique(),

		// Database index for faster search
		index.Fields("tenant_id", "role"),
	}
}
