package schema // Part of the "schema" package

// Imports
import (
	"time"

	// Imports
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuditLog records who did what. Rows are never updated.
// tenant_id and actor_id are plain numbers (no foreign keys) so history survives deletions
// and super-admin actions (no tenant) can be logged too.
type AuditLog struct{ ent.Schema }

func (AuditLog) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column tenant_id (Int)
		field.Int("tenant_id").Optional().Nillable().Immutable(),

		// Column actor_id (Int)
		field.Int("actor_id").Optional().Nillable().Immutable(),

		// Column action (String)
		field.String("action").NotEmpty().MaxLen(100).Immutable(),

		// Column entity_type (String)
		field.String("entity_type").NotEmpty().MaxLen(50).Immutable(),

		// Column entity_id (Int)
		field.Int("entity_id").Optional().Nillable().Immutable(),

		// Column details (JSON)
		field.JSON("details", map[string]any{}).Optional(),

		// Column created_at (Time)
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	// Return the result
	return []ent.Index{
		// Database index for faster search
		index.Fields("tenant_id", "created_at"),

		// Database index for faster search
		index.Fields("tenant_id", "entity_type", "entity_id"),
	}
}
