package pagination

import (
	"fmt"
	"math"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 100
)

type PaginationParams struct {
	Page  int    `form:"page" binding:"omitempty,min=1"`
	Limit int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Sort  string `form:"sort" binding:"omitempty"`
	Order string `form:"order" binding:"omitempty,oneof=asc desc ASC DESC"`
}

type PaginationMetadata struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	TotalPages  int   `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrev     bool  `json:"has_prev"`
}

type PaginatedResponse struct {
	Status    string             `json:"status,omitempty"`
	Docs      interface{}        `json:"docs"`
	Metadata  PaginationMetadata `json:"metadata"`
	Message   string             `json:"message,omitempty"`
	Timestamp string             `json:"timestamp"`
}

func ParsePagination(params PaginationParams) PaginationParams {
	if params.Page <= 0 {
		params.Page = DefaultPage
	}

	if params.Limit <= 0 {
		params.Limit = DefaultLimit
	} else if params.Limit > MaxLimit {
		params.Limit = MaxLimit
	}

	if params.Order == "" {
		params.Order = "desc"
	} else {
		params.Order = strings.ToLower(params.Order)
	}

	return params
}

func GetOffset(page, limit int) int {
	return (page - 1) * limit
}

func BuildPaginationMetadata(page int, limit int, total int64) PaginationMetadata {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return PaginationMetadata{
		CurrentPage: page,
		PerPage:     limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrev:     page > 1,
	}
}

func GetMongoDBSortOptions(sortField, order string) interface{} {
	if sortField == "" {
		return nil
	}

	orderDirection := 1 // default ascending
	if strings.ToLower(order) == "desc" {
		orderDirection = -1
	}

	return bson.M{
		sortField: orderDirection,
	}
}

func GetPostgreSQLOptions(sortField, order string) string {
	if sortField == "" {
		return ""
	}

	return fmt.Sprintf("ORDER BY %s %s", sortField, strings.ToUpper(order))
}
