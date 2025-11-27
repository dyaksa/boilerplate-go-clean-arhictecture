package pagination

import (
	"fmt"
	"testing"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		name     string
		input    PaginationParams
		expected PaginationParams
	}{
		{
			name:     "Default values",
			input:    PaginationParams{},
			expected: PaginationParams{Page: 1, Limit: 20, Order: "desc"},
		},
		{
			name:     "Custom values",
			input:    PaginationParams{Page: 2, Limit: 10, Order: "asc"},
			expected: PaginationParams{Page: 2, Limit: 10, Order: "asc"},
		},
		{
			name:     "Limit exceeds max",
			input:    PaginationParams{Page: 1, Limit: 200},
			expected: PaginationParams{Page: 1, Limit: 100, Order: "desc"},
		},
		{
			name:     "Invalid page",
			input:    PaginationParams{Page: 0, Limit: 10},
			expected: PaginationParams{Page: 1, Limit: 10, Order: "desc"},
		},
		{
			name:     "Uppercase order",
			input:    PaginationParams{Page: 1, Limit: 10, Order: "ASC"},
			expected: PaginationParams{Page: 1, Limit: 10, Order: "asc"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParsePagination(tt.input)
			if result.Page != tt.expected.Page {
				t.Errorf("Expected page %d, got %d", tt.expected.Page, result.Page)
			}
			if result.Limit != tt.expected.Limit {
				t.Errorf("Expected limit %d, got %d", tt.expected.Limit, result.Limit)
			}
			if result.Order != tt.expected.Order {
				t.Errorf("Expected order %s, got %s", tt.expected.Order, result.Order)
			}
		})
	}
}

func TestGetOffset(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		limit    int
		expected int
	}{
		{"First page", 1, 20, 0},
		{"Second page", 2, 20, 20},
		{"Third page", 3, 10, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetOffset(tt.page, tt.limit)
			if result != tt.expected {
				t.Errorf("Expected offset %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestBuildPaginationMetadata(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		limit    int
		total    int64
		expected PaginationMetadata
	}{
		{
			name:  "First page with results",
			page:  1,
			limit: 20,
			total: 100,
			expected: PaginationMetadata{
				CurrentPage: 1,
				PerPage:     20,
				Total:       100,
				TotalPages:  5,
				HasNext:     true,
				HasPrev:     false,
			},
		},
		{
			name:  "Middle page",
			page:  2,
			limit: 20,
			total: 100,
			expected: PaginationMetadata{
				CurrentPage: 2,
				PerPage:     20,
				Total:       100,
				TotalPages:  5,
				HasNext:     true,
				HasPrev:     true,
			},
		},
		{
			name:  "Last page",
			page:  5,
			limit: 20,
			total: 100,
			expected: PaginationMetadata{
				CurrentPage: 5,
				PerPage:     20,
				Total:       100,
				TotalPages:  5,
				HasNext:     false,
				HasPrev:     true,
			},
		},
		{
			name:  "Empty results",
			page:  1,
			limit: 20,
			total: 0,
			expected: PaginationMetadata{
				CurrentPage: 1,
				PerPage:     20,
				Total:       0,
				TotalPages:  0,
				HasNext:     false,
				HasPrev:     false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildPaginationMetadata(tt.page, tt.limit, tt.total)
			if result.CurrentPage != tt.expected.CurrentPage {
				t.Errorf("Expected current page %d, got %d", tt.expected.CurrentPage, result.CurrentPage)
			}
			if result.PerPage != tt.expected.PerPage {
				t.Errorf("Expected per page %d, got %d", tt.expected.PerPage, result.PerPage)
			}
			if result.Total != tt.expected.Total {
				t.Errorf("Expected total %d, got %d", tt.expected.Total, result.Total)
			}
			if result.TotalPages != tt.expected.TotalPages {
				t.Errorf("Expected total pages %d, got %d", tt.expected.TotalPages, result.TotalPages)
			}
			if result.HasNext != tt.expected.HasNext {
				t.Errorf("Expected has next %v, got %v", tt.expected.HasNext, result.HasNext)
			}
			if result.HasPrev != tt.expected.HasPrev {
				t.Errorf("Expected has prev %v, got %v", tt.expected.HasPrev, result.HasPrev)
			}
		})
	}
}

func TestGetMongoDBSortOptions(t *testing.T) {
	tests := []struct {
		name     string
		sort     string
		order    string
		expected map[string]int
	}{
		{"No sort", "", "", nil},
		{"Default order", "name", "", map[string]int{"name": 1}},
		{"Ascending order", "name", "asc", map[string]int{"name": 1}},
		{"Descending order", "name", "desc", map[string]int{"name": -1}},
		{"Uppercase order", "name", "ASC", map[string]int{"name": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetMongoDBSortOptions(tt.sort, tt.order)
			if tt.expected == nil && result != nil {
				t.Errorf("Expected nil, got %v", result)
				return
			}
			if tt.expected != nil {
				if result == nil {
					t.Errorf("Expected %v, got nil", tt.expected)
					return
				}
				resultMap := result.(map[string]int)
				for key, val := range tt.expected {
					if resultMap[key] != val {
						t.Errorf("Expected %s: %d, got %s: %d", key, val, key, resultMap[key])
					}
				}
			}
		})
	}
}

func TestValidatePagination(t *testing.T) {
	tests := []struct {
		name    string
		page    int
		limit   int
		wantErr bool
	}{
		{"Valid pagination", 1, 20, false},
		{"Invalid page (zero)", 0, 20, true},
		{"Invalid page (negative)", -1, 20, true},
		{"Invalid limit (zero)", 1, 0, true},
		{"Invalid limit (negative)", 1, -1, true},
		{"Invalid limit (too large)", 1, 200, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePagination(tt.page, tt.limit)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePagination() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func validatePagination(page, limit int) error {
	if page < 1 {
		return fmt.Errorf("page must be greater than 0")
	}

	if limit < 1 {
		return fmt.Errorf("limit must be greater than 0")
	}

	if limit > MaxLimit {
		return fmt.Errorf("limit cannot exceed %d", MaxLimit)
	}

	return nil
}
