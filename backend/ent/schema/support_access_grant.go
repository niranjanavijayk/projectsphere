package schema // Part of the "schema" package

// Imports
import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SupportAccessGrant gives the Super Admin temporary, read-only access to one tenant.
type SupportAccessGrant struct{ ent.Schema }

func (SupportAccessGrant) Mixin() []ent.Mixin {
	// Return the result
	return []ent.Mixin{TimeMixin{}}
}

func (SupportAccessGrant) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column tenant_id (Int)
		field.Int("tenant_id"),

		// Column granted_by_id (Int)
		field.Int("granted_by_id"),

		// Column reason (String)
		field.String("reason").Optional().MaxLen(500),

		// Column expires_at (Time)
		field.Time("expires_at"),

		// Column revoked_at (Time)
		field.Time("revoked_at").Optional().Nillable(),

		// Column revoked_by_id (Int)
		field.Int("revoked_by_id").Optional().Nillable(),
	}
}

func (SupportAccessGrant) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("tenant_id", "expires_at"),

		// Database index for faster search
		index.Fields("tenant_id", "revoked_at"),
	}
}
