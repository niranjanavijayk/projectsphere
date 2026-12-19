package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuditLog records who did what. Rows are never updated.
// tenant_id and actor_id are plain numbers (no foreign keys) so history survives deletions
// and super-admin actions (no tenant) can be logged too.
type AuditLog struct{ ent.Schema }

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id").Optional().Nillable().Immutable(),
		field.Int("actor_id").Optional().Nillable().Immutable(),
		field.String("action").NotEmpty().MaxLen(100).Immutable(),
		field.String("entity_type").NotEmpty().MaxLen(50).Immutable(),
		field.Int("entity_id").Optional().Nillable().Immutable(),
		field.JSON("details", map[string]any{}).Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "created_at"),
		index.Fields("tenant_id", "entity_type", "entity_id"),
	}
}
