// Package pagination provides utilities for paginated API responses.
package pagination

import (
	"math"
)

// Request holds pagination parameters from the client.
type Request struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// Default returns default pagination values.
func (r *Request) Default() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 {
		r.PageSize = 20
	}
	if r.PageSize > 100 {
		r.PageSize = 100
	}
}

// Offset returns the SQL offset based on page and page size.
func (r Request) Offset() int {
	return (r.Page - 1) * r.PageSize
}

// Limit returns the SQL limit (page size).
func (r Request) Limit() int {
	return r.PageSize
}

// Response holds paginated response metadata.
type Response struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// Result wraps paginated data with pagination metadata.
type Result[T any] struct {
	Data       T        `json:"data"`
	Pagination Response `json:"pagination"`
}

// NewResult creates a paginated result with metadata.
func NewResult[T any](data T, req Request, totalItems int64) Result[T] {
	totalPages := int(math.Ceil(float64(totalItems) / float64(req.PageSize)))

	return Result[T]{
		Data: data,
		Pagination: Response{
			Page:       req.Page,
			PageSize:   req.PageSize,
			TotalItems: totalItems,
			TotalPages: totalPages,
			HasNext:    req.Page < totalPages,
			HasPrev:    req.Page > 1,
		},
	}
}