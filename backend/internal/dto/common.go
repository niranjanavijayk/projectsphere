package dto

// Page is the standard envelope for every paginated list endpoint.
type Page[T any] struct {
	Data     []T `json:"data"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

// NewPage never returns a nil Data slice, so JSON shows [] and not null.
func NewPage[T any](data []T, page, pageSize, total int) Page[T] {
	if data == nil {
		data = []T{}
	}
	return Page[T]{Data: data, Page: page, PageSize: pageSize, Total: total}
}
