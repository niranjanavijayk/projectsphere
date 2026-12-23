package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// PlatformSetting is the single row of platform-wide settings. It holds no tenant data.
type PlatformSetting struct{ ent.Schema }

func (PlatformSetting) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (PlatformSetting) Fields() []ent.Field {
	return []ent.Field{
		field.String("support_email").Optional().MaxLen(254),
		field.Bool("allow_new_organizations").Default(true),
	}
}
