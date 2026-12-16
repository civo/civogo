package api

// PageInfo is the pagination metadata returned by every v3 list endpoint.
type PageInfo struct {
	Page            int `json:"page"`
	PerPage         int `json:"perPage"`
	ItemsCount      int `json:"itemsCount"`
	TotalItemsCount int `json:"totalItemsCount"`
	TotalPages      int `json:"totalPages"`
}

// PageParams selects a page of a list endpoint. The zero value asks for
// the server defaults.
type PageParams struct {
	Page    int
	PerPage int
}
