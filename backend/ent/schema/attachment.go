package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Attachment is file metadata. The file itself is stored on disk under stored_name.
type Attachment struct{ ent.Schema }

func (Attachment) Mixin() []ent.Mixin {
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		field.String("original_name").NotEmpty().MaxLen(255),
		field.String("stored_name").NotEmpty().MaxLen(100).Unique(),
		field.String("content_type").NotEmpty().MaxLen(150),
		field.Int64("size_bytes").NonNegative(),
		field.Int("task_id"),
		field.Int("uploaded_by_id"),
	}
}

func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required(),
		edge.To("uploaded_by", User.Type).Field("uploaded_by_id").Unique().Required(),
	}
}

func (Attachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("task_id"),
	}
}
