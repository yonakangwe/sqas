package models

type Pagination struct {
	Page        int32 `json:"page"`
	PageSize    int32 `json:"page_size"`
	TotalItems  int32 `json:"total_items"`
	NextPage    int32 `json:"next_page,omitempty"`
	LastPage    int32 `json:"last_page"`
	IsFirstPage bool  `json:"is_first_page"`
	IsLastPage  bool  `json:"is_last_page"`
}
