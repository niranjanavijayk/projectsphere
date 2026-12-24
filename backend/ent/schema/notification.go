package schema // Part of the "schema" package

// Imports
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
	// Return the result
	return []ent.Mixin{TenantMixin{}, TimeMixin{}}
}

func (Notification) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column user_id (Int)
		field.Int("user_id"),

		// Column type (String)
		field.String("type").NotEmpty().MaxLen(50),

		// Column message (String)
		field.String("message").NotEmpty().MaxLen(500),

		// Column is_read (Bool)
		field.Bool("is_read").Default(false),

		// Column entity_type (String)
		field.String("entity_type").Optional().MaxLen(50),

		// Column entity_id (Int)
		field.Int("entity_id").Optional().Nillable(),
	}
}

func (Notification) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: user
		edge.To("user", User.Type).Field("user_id").Unique().Required().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Notification) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("tenant_id", "user_id", "is_read"),
	}
}
