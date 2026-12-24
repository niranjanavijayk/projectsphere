package schema // Part of the "schema" package

// Imports
import (
	"time"

	// Imports
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// TimeMixin adds created_at and updated_at to a schema.
type TimeMixin struct{ mixin.Schema }

func (TimeMixin) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column created_at (Time)
		field.Time("created_at").Default(time.Now).Immutable(),

		// Column updated_at (Time)
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// TenantMixin marks a schema as tenant-owned: every row belongs to exactly one
// tenant and that tenant can never be changed afterwards (Immutable).
// Every query on these tables MUST filter by tenant_id (done in repositories).
type TenantMixin struct{ mixin.Schema }

func (TenantMixin) Fields() []ent.Field {
	// Return the result
	return []ent.Field{
		// Column tenant_id (Int)
		field.Int("tenant_id").Immutable(),
	}
}

func (TenantMixin) Edges() []ent.Edge {
	// Return the result
	return []ent.Edge{
		// Relationship: tenant
		edge.To("tenant", Tenant.Type).
			Field("tenant_id").
			Unique().
			Required().
			Immutable(),
	}
}
