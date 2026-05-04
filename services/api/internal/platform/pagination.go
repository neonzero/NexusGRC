package platform

import (
	"net/http"
	"strconv"
)

type pagination struct {
	page     int
	perPage  int
	offset   int
	orderBy  string
	orderDir string
}

type filter struct {
	field    string
	operator string
	value    string
}

type queryOptions struct {
	pagination pagination
	filters    []filter
	search     string
}

func parseQueryOptions(r *http.Request) queryOptions {
	q := r.URL.Query()

	// Parse pagination
	page := 1
	if p := q.Get("page"); p != "" {
		if i, err := strconv.Atoi(p); err == nil && i > 0 {
			page = i
		}
	}

	perPage := 50
	if pp := q.Get("perPage"); pp != "" {
		if i, err := strconv.Atoi(pp); err == nil && i > 0 && i <= 500 {
			perPage = i
		}
	}

	offset := (page - 1) * perPage

	// Parse sorting
	orderBy := q.Get("orderBy")
	if orderBy == "" {
		orderBy = "title"
	}

	orderDir := q.Get("orderDir")
	if orderDir != "ASC" && orderDir != "DESC" {
		orderDir = "ASC"
	}

	// Parse filters
	var filters []filter
	for key := range q {
		if len(key) > 7 && key[:7] == "filter[" && key[len(key)-1] == ']' {
			field := key[7 : len(key)-1]
			if value := q.Get(key); value != "" {
				filters = append(filters, filter{
					field:    field,
					operator: "eq",
					value:    value,
				})
			}
		}
	}

	search := q.Get("search")

	return queryOptions{
		pagination: pagination{
			page:     page,
			perPage:  perPage,
			offset:   offset,
			orderBy:  orderBy,
			orderDir: orderDir,
		},
		filters: filters,
		search:  search,
	}
}

func writePaginatedResponse(w http.ResponseWriter, r *http.Request, total int, items any, opts queryOptions) {
	totalPages := (total + opts.pagination.perPage - 1) / opts.pagination.perPage

	writeJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]any{
			"total":       total,
			"page":        opts.pagination.page,
			"perPage":     opts.pagination.perPage,
			"totalPages":  totalPages,
			"hasNext":     opts.pagination.page < totalPages,
			"hasPrev":     opts.pagination.page > 1,
			"orderBy":     opts.pagination.orderBy,
			"orderDir":    opts.pagination.orderDir,
			"search":      opts.search,
			"filters":     opts.filters,
		},
	}, nil)
}