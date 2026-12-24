package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Comment is a message written on a task.
type Comment struct{ ent.Schema }

func (Comment) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Comment) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column body (Text)
		field.Text("body").NotEmpty(),

		// Column task_id (Int)
		field.Int("task_id"),

		// Column author_id (Int)
		field.Int("author_id"),
	}
}

func (Comment) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: task
		edge.From("task", Task.Type).Ref("comments").Field("task_id").Unique().Required(),

		// Relationship: author
		edge.To("author", User.Type).Field("author_id").Unique().Required(),
	}
}

func (Comment) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("task_id", "created_at"),
	}
}
