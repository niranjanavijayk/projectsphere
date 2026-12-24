package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Project groups tasks and members inside one tenant.
type Project struct{ ent.Schema }

func (Project) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Project) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column name (String)
		field.String("name").NotEmpty().MaxLen(200),

		// Column description (Text)
		field.Text("description").Optional(),

		// Column status (Enum)
		field.Enum("status").Values("planning", "active", "on_hold", "completed", "archived").Default("planning"),

		// Column priority (Enum)
		field.Enum("priority").Values("low", "medium", "high", "critical").Default("medium"),

		// Column start_date (Time)
		field.Time("start_date").Optional().Nillable(),

		// Column end_date (Time)
		field.Time("end_date").Optional().Nillable(),

		// Column manager_id (Int)
		field.Int("manager_id"),
	}
}

func (Project) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: manager
		edge.To("manager", User.Type).Field("manager_id").Unique().Required(),

		// Relationship: tasks
		edge.To("tasks", Task.Type).Annotations(entsql.OnDelete(entsql.Cascade)),

		// Relationship: members
		edge.To("members", ProjectMember.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Project) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("tenant_id", "status"),

		// Database index for faster search
		index.Fields("tenant_id", "name"),

		// Database index for faster search
		index.Fields("manager_id"),
	}
}
