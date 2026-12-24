package repository // Part of the "repository" package

// Imports
import "entgo.io/ent/dialect/sql"

// Imports
import "projectsphere/ent"

// ListOptions is shared by every list query: search text, sorting and paging.
type ListOptions struct {
	Q      string
	Sort   string // must be a key of the entity's allowed-sort map, otherwise the default is used
	Desc   bool   // Field: desc
	Limit  int    // Field: limit
	Offset int    // Field: offset
}

// orderBy turns a user-supplied sort name into a safe column name.
// Only names in `allowed` are accepted, so no user text ever reaches the SQL.
func orderBy(allowed map[string]string, requested, fallback string, desc bool) func(*sql.Selector) {
	field, ok := allowed[requested]

	// Stop if not valid
	if !ok {
		// Keep a value in field
		field = fallback
	}

	// Check the condition
	if desc {
		// Return the result
		return ent.Desc(field)
	}

	// Return the result
	return ent.Asc(field)
}
