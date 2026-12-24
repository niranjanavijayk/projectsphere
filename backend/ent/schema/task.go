package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Task is a unit of work inside a project.
type Task struct{ ent.Schema }

func (Task) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Task) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column title (String)
		field.String("title").NotEmpty().MaxLen(250),

		// Column description (Text)
		field.Text("description").Optional(),

		// Column status (Enum)
		field.Enum("status").Values("todo", "in_progress", "in_review", "done").Default("todo"),

		// Column priority (Enum)
		field.Enum("priority").Values("low", "medium", "high", "critical").Default("medium"),

		// Column due_date (Time)
		field.Time("due_date").Optional().Nillable(),

		// Column project_id (Int)
		field.Int("project_id"),

		// Column assignee_id (Int)
		field.Int("assignee_id").Optional().Nillable(),

		// Column creator_id (Int)
		field.Int("creator_id"),
	}
}

func (Task) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: project
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").Unique().Required(),

		// Relationship: assignee
		edge.To("assignee", User.Type).Field("assignee_id").Unique(),

		// Relationship: creator
		edge.To("creator", User.Type).Field("creator_id").Unique().Required(),

		// Relationship: comments
		edge.To("comments", Comment.Type).Annotations(entsql.OnDelete(entsql.Cascade)),

		// Relationship: attachments
		edge.To("attachments", Attachment.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Task) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("tenant_id", "status"),

		// Database index for faster search
		index.Fields("tenant_id", "due_date"),

		// Database index for faster search
		index.Fields("tenant_id", "assignee_id"),

		// Database index for faster search
		index.Fields("project_id"),
	}
}
