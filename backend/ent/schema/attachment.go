package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Attachment is file metadata. The file itself is stored on disk under stored_name.
type Attachment struct{ ent.Schema }

func (Attachment) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Attachment) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column original_name (String)
		field.String("original_name").NotEmpty().MaxLen(255),

		// Column stored_name (String)
		field.String("stored_name").NotEmpty().MaxLen(100).Unique(),

		// Column content_type (String)
		field.String("content_type").NotEmpty().MaxLen(150),

		// Column size_bytes (Int64)
		field.Int64("size_bytes").NonNegative(),

		// Column task_id (Int)
		field.Int("task_id"),

		// Column uploaded_by_id (Int)
		field.Int("uploaded_by_id"),
	}
}

func (Attachment) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: task
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required(),

		// Relationship: uploaded_by
		edge.To("uploaded_by", User.Type).Field("uploaded_by_id").Unique().Required(),
	}
}

func (Attachment) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("task_id"),
	}
}
