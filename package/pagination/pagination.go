package pagination

import (
	"fmt"
	"sqas/package/models"
)

const (
	_               = iota
	FirstPage int32 = iota
)

func GetPaginationData(page, pageSize, totalCount int32) *models.Pagination {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 10
	}

	lastPage := (totalCount + pageSize - 1) / pageSize // Ceiling division to get the total number of pages
	nextPage := page + 1
	if nextPage > lastPage {
		nextPage = lastPage
	}

	isLastPage := page >= lastPage
	if isLastPage {
		nextPage = 0
	}

	var isFirstPage bool
	if page == 1 {
		isFirstPage = true
	}

	pagination := &models.Pagination{
		Page:        page,
		PageSize:    pageSize,
		TotalItems:  totalCount,
		NextPage:    nextPage,
		LastPage:    lastPage,
		IsFirstPage: isFirstPage,
		IsLastPage:  isLastPage,
	}

	return pagination
}

func BuildPagination(current, total, delta int32) []string {
	var pages []string
	start := max(2, current-delta)
	end := min(total-1, current+delta)

	pages = append(pages, "1")

	if start > 2 {
		pages = append(pages, "...")
	}

	for i := start; i <= end; i++ {
		pages = append(pages, fmt.Sprintf("%d", i))
	}

	if end < total-1 {
		pages = append(pages, "...")
	}

	if total > 1 {
		pages = append(pages, fmt.Sprintf("%d", total))
	}

	return pages
}
