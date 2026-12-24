package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ProjectMember says that a user takes part in a project.
type ProjectMember struct{ ent.Schema }

func (ProjectMember) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (ProjectMember) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column project_id (Int)
		field.Int("project_id"),

		// Column user_id (Int)
		field.Int("user_id"),
	}
}

func (ProjectMember) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: project
		edge.From("project", Project.Type).Ref("members").Field("project_id").Unique().Required(),

		// Relationship: user
		edge.To("user", User.Type).Field("user_id").Unique().Required().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (ProjectMember) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("project_id", "user_id").Unique(),

		// Database index for faster search
		index.Fields("tenant_id", "user_id"),
	}
}
