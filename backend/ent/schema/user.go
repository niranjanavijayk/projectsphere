package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// User is a person who can log in. Super admins have no tenant (tenant_id is NULL).
type User struct{ ent.Schema }

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id").Optional().Nillable(),
		field.String("name").NotEmpty().MaxLen(150),
		// Email is unique across the whole platform because the login page has no tenant field.
		field.String("email").NotEmpty().MaxLen(254),
		field.String("password_hash").Sensitive(),
		field.Enum("role").Values("super_admin", "org_admin", "project_manager", "team_member"),
		field.Bool("is_active").Default(true),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tenant", Tenant.Type).Field("tenant_id").Unique(),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").Unique(),
		index.Fields("tenant_id", "role"),
	}
}
