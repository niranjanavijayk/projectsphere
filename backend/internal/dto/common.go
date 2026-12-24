package dto // Part of the "dto" package

// Page is the standard envelope for every paginated list endpoint.
type Page[T any] struct {
	Data     []T `json:"data"`      // JSON field "data"
	Page     int `json:"page"`      // JSON field "page"
	PageSize int `json:"page_size"` // JSON field "page_size"
	Total    int `json:"total"`     // JSON field "total"
}

// NewPage never returns a nil Data slice, so JSON shows [] and not null.
func NewPage[T any](data []T, page, pageSize, total int) Page[T] {
	// Check the condition
	if data == nil {
		// Keep a value in data
		data = []T{}
	}

	// Return the result
	return Page[T]{Data: data, Page: page, PageSize: pageSize, Total: total}
}
