package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Tenant is one customer organization using the platform.
type Tenant struct{ ent.Schema }

func (Tenant) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(150).Unique(),
		// code is the unique, human-readable tenant identifier (e.g. "acme").
		field.String("code").NotEmpty().MaxLen(50).Unique().Immutable(),
		field.String("contact_name").Optional().MaxLen(150),
		field.String("contact_email").NotEmpty().MaxLen(254),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}
