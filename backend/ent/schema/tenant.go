package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Tenant is one customer organization using the platform.
type Tenant struct{ ent.Schema }

func (Tenant) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TimeMixin{}}
}

func (Tenant) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column name (String)
		field.String("name").NotEmpty().MaxLen(150).Unique(),
		// code is the unique, human-readable tenant identifier (e.g. "acme").
		field.String("code").NotEmpty().MaxLen(50).Unique().Immutable(),

		// Column contact_name (String)
		field.String("contact_name").Optional().MaxLen(150),

		// Column contact_email (String)
		field.String("contact_email").NotEmpty().MaxLen(254),

		// Column status (Enum)
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}
