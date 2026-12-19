package repository

import "entgo.io/ent/dialect/sql"

import "projectsphere/ent"

// ListOptions is shared by every list query: search text, sorting and paging.
type ListOptions struct {
	Q      string
	Sort   string // must be a key of the entity's allowed-sort map, otherwise the default is used
	Desc   bool
	Limit  int
	Offset int
}

// orderBy turns a user-supplied sort name into a safe column name.
// Only names in `allowed` are accepted, so no user text ever reaches the SQL.
func orderBy(allowed map[string]string, requested, fallback string, desc bool) func(*sql.Selector) {
	field, ok := allowed[requested]
	if !ok {
		field = fallback
	}
	if desc {
		return ent.Desc(field)
	}
	return ent.Asc(field)
}
