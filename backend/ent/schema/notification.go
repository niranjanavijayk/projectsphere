package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Notification is an in-app message for one user.
type Notification struct{ ent.Schema }

func (Notification) Mixin() []ent.Mixin {
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id"),
		field.String("type").NotEmpty().MaxLen(50),
		field.String("message").NotEmpty().MaxLen(500),
		field.Bool("is_read").Default(false),
		field.String("entity_type").Optional().MaxLen(50),
		field.Int("entity_id").Optional().Nillable(),
	}
}

func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).Field("user_id").Unique().Required().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id", "is_read"),
	}
}
