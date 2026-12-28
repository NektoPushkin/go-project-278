package handlers

import (
	"database/sql"
	"log"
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
		log.Println("add to visits error: ", err)
	}

	c.Header("Cache-Control", "public, max-age=60")
	c.Redirect(statusCode, short.OriginalUrl)
}

func (r *RedirectHandler) GetVisitedList(c *gin.Context) {
	ctx := c.Request.Context()

	page, err := parsePage(c, visitsSortFields)
	if err != nil {
		badRequest(c, err)
		return
	}

	ret, err := r.Queries.VisitsList(ctx, db.VisitsListParams{
		Limit:     page.Limit,
		Offset:    page.Offset,
		SortOrder: page.SortOrder,
		SortBy:    page.SortBy,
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

	setContentRange(c, "link_visits", page.Offset, len(ret), total)
	c.JSON(http.StatusOK, ret)
}
