package handlers

import (
	"database/sql"
	"fmt"
	"net/http"

	db "np-shortcutter/db/generated"

	"github.com/gin-gonic/gin"
)

type RedirectHandler struct {
	Queries *db.Queries
}

func NewRedirectHandler(queries *db.Queries) *RedirectHandler {
	return &RedirectHandler{Queries: queries}
}

func (r *RedirectHandler) Register(e *gin.Engine) {
	e.GET("/r/:code", r.MakeRedirect)
	e.GET("/api/link_visits", r.GetVisitedList)
}

func (r *RedirectHandler) MakeRedirect(c *gin.Context) {
	code := c.Param("code")
	ctx := c.Request.Context()
	short, err := r.Queries.GetShortByShortName(ctx, code)
	statusCode := http.StatusFound
	if err != nil {
		handleDBError(c, err)
		return
	}
	err = r.Queries.AddToVisits(ctx, db.AddToVisitsParams{
		LinkID:    short.ID,
		Ip:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Referer:   sql.NullString{String: c.Request.Referer(), Valid: c.Request.Referer() != ""},
		Status:    int32(statusCode),
	})
	if err != nil {
		internalServerError(c, err)
		return
	}

	c.Header("Cache-Control", "public, max-age=60")
	c.Redirect(statusCode, short.OriginalUrl)
}

func (r *RedirectHandler) GetVisitedList(c *gin.Context) {
	ctx := c.Request.Context()
	var start int32 = 0
	var end int32 = 9
	rng := c.Query("range")
	if rng != "" {
		if _, err := fmt.Sscanf(rng, "[%d,%d]", &start, &end); err != nil {
			badRequest(c, ErrInvalidRange)
			return
		}
	}
	var order_by = "id"
	var order_dir = "DESC"

	sort := c.Query("sort")

	if sort != "" {
		if _, err := fmt.Sscanf(sort, "[%q,%q]", &order_by, &order_dir); err != nil {
			badRequest(c, ErrInvalidOrder)
			return
		}
	}

	limit := end - start + 1
	offset := start

	if limit <= 0 || offset < 0 {
		badRequest(c, ErrInvalidRange)
		return
	}

	ret, err := r.Queries.VisitsList(ctx, db.VisitsListParams{
		Limit:     limit,
		Offset:    offset,
		SortOrder: order_dir,
		SortBy:    order_by,
	})

	if err != nil {
		handleDBError(c, err)
		return
	}

	total, err := r.Queries.GetTotalVisits(ctx)
	if err != nil {
		handleDBError(c, err)
		return
	}

	first := int(offset)
	last := first + len(ret) - 1
	last = max(last, first)
	c.Header("Content-Range", fmt.Sprintf("link_visits %d-%d/%d", first, last, total))

	c.JSON(http.StatusOK, ret)
}
