package dto

type PaginationQuery struct {
	Page 	int    `query:"page" validate:"omitempty,min=1"`
	Limit 	int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Sort 	string `query:"sort" validate:"omitempty"`
	Order 	string `query:"order" validate:"omitempty,oneof=asc desc"`
}

type FilterQuery struct {
	Search  string   `query:"search" validate:"omitempty"`
	Pagination PaginationQuery
}

type ApiResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Status  int    `json:"status"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}