package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SupportAccessGrant gives the Super Admin temporary, read-only access to one tenant.
type SupportAccessGrant struct{ ent.Schema }

func (SupportAccessGrant) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (SupportAccessGrant) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.Int("granted_by_id"),
		field.String("reason").Optional().MaxLen(500),
		field.Time("expires_at"),
		field.Time("revoked_at").Optional().Nillable(),
		field.Int("revoked_by_id").Optional().Nillable(),
	}
}

func (SupportAccessGrant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "expires_at"),
		index.Fields("tenant_id", "revoked_at"),
	}
}
