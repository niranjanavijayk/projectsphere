package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// PlatformSetting is the single row of platform-wide settings. It holds no tenant data.
type PlatformSetting struct{ ent.Schema }

func (PlatformSetting) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TimeMixin{}}
}

func (PlatformSetting) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column support_email (String)
		field.String("support_email").Optional().MaxLen(254),

		// Column allow_new_organizations (Bool)
		field.Bool("allow_new_organizations").Default(true),
	}
}
