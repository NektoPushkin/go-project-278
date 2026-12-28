package handlers

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	defaultPageStart int32 = 0
	defaultPageEnd   int32 = 9

	sortAsc  = "ASC"
	sortDesc = "DESC"
)

var (
	shortSortFields = map[string]struct{}{
		"id":           {},
		"short_name":   {},
		"short_url":    {},
		"original_url": {},
	}
	visitsSortFields = map[string]struct{}{
		"id":         {},
		"link_id":    {},
		"ip":         {},
		"status":     {},
		"created_at": {},
	}
)

type pageQuery struct {
	Limit     int32
	Offset    int32
	SortBy    string
	SortOrder string
}

func parsePage(c *gin.Context, allowed map[string]struct{}) (pageQuery, error) {
	start := defaultPageStart
	end := defaultPageEnd

	if rng := c.Query("range"); rng != "" {
		if _, err := fmt.Sscanf(rng, "[%d,%d]", &start, &end); err != nil {
			return pageQuery{}, ErrInvalidRange
		}
	}

	limit := end - start + 1
	if limit <= 0 || start < 0 {
		return pageQuery{}, ErrInvalidRange
	}

	orderBy := "id"
	orderDir := sortDesc

	if sort := c.Query("sort"); sort != "" {
		if _, err := fmt.Sscanf(sort, "[%q,%q]", &orderBy, &orderDir); err != nil {
			return pageQuery{}, ErrInvalidOrder
		}
		if _, ok := allowed[orderBy]; !ok {
			return pageQuery{}, ErrInvalidOrder
		}
		orderDir = strings.ToUpper(orderDir)
		if orderDir != sortAsc && orderDir != sortDesc {
			return pageQuery{}, ErrInvalidOrder
		}
	}

	return pageQuery{
		Limit:     limit,
		Offset:    start,
		SortBy:    orderBy,
		SortOrder: orderDir,
	}, nil
}

func setContentRange(c *gin.Context, resource string, offset int32, count int, total int64) {
	first := int(offset)
	last := first + count - 1
	last = max(last, first)
	c.Header("Content-Range", fmt.Sprintf("%s %d-%d/%d", resource, first, last, total))
}
