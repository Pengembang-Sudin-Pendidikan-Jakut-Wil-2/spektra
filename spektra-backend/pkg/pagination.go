package pkg

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func GetPagination(c *gin.Context) Pagination {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	return Pagination{
		Page:   page,
		Limit:  limit,
		Offset: offset,
	}
}

func CalculateTotalPages(totalRows int64, limit int) int {
	if limit == 0 {
		return 0
	}
	return int(math.Ceil(float64(totalRows) / float64(limit)))
}

func GeneratePaginationFromRequest(c *gin.Context) *Pagination {
	var req struct {
		Page  int `json:"page"`
		Limit int `json:"limit"`
	}

	// Try to bind JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Page = 1
		req.Limit = 10
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	offset := (req.Page - 1) * req.Limit

	return &Pagination{
		Page:   req.Page,
		Limit:  req.Limit,
		Offset: offset,
	}
}

func CalculatePaginationMeta(page, limit int, totalRows int64) *PaginationMeta {
	totalPages := CalculateTotalPages(totalRows, limit)
	return &PaginationMeta{
		Page:       page,
		Limit:      limit,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	}
}
