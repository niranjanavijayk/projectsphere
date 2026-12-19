package schema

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
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").NotEmpty().MaxLen(250),
		field.Text("description").Optional(),
		field.Enum("status").Values("todo", "in_progress", "in_review", "done").Default("todo"),
		field.Enum("priority").Values("low", "medium", "high", "critical").Default("medium"),
		field.Time("due_date").Optional().Nillable(),
		field.Int("project_id"),
		field.Int("assignee_id").Optional().Nillable(),
		field.Int("creator_id"),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").Unique().Required(),
		edge.To("assignee", User.Type).Field("assignee_id").Unique(),
		edge.To("creator", User.Type).Field("creator_id").Unique().Required(),
		edge.To("comments", Comment.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("attachments", Attachment.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "due_date"),
		index.Fields("tenant_id", "assignee_id"),
		index.Fields("project_id"),
	}
}
