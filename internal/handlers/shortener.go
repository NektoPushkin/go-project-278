package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	db "np-shortcutter/db/generated"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type ShortParams struct {
	ShortName   string `json:"short_name" binding:"min=6,max=10"`
	OriginalUrl string `json:"original_url" binding:"required,min=10,max=255"`
}

type ShortHandler struct {
	Queries *db.Queries
	BaseUrl string
}

func NewShortHandler(queries *db.Queries, baseUrl string) *ShortHandler {
	return &ShortHandler{Queries: queries, BaseUrl: baseUrl}
}

// ctxForDB возвращает контекст для запросов к БД. Передавать сам *gin.Context нельзя:
// gin переиспользует его из пула, а database/sql удерживает переданный контекст в
// фоновой горутине (Rows.awaitDone) — это приводит к гонке данных.
func ctxForDB(c *gin.Context) context.Context {
	return c.Request.Context()
}

func (h *ShortHandler) Register(rg *gin.RouterGroup) {
	rg.POST("", h.Create)
	rg.GET("/:id", h.Get)
	rg.GET("", h.List)
	rg.PUT("/:id", h.Update)
	rg.DELETE("/:id", h.Delete)
}

func (h *ShortHandler) Create(c *gin.Context) {
	params, ok := h.parseAndValidateParams(c)

	if !ok {
		badRequest(c, ErrInvalidParameters)
		return
	}

	createParams := db.CreateShortsParams{
		ShortName:   params.ShortName,
		OriginalUrl: params.OriginalUrl,
	}

	for {
		if params.ShortName == "" {
			genName, err := generateShortUrl()
			if err != nil {
				internalServerError(c)
				return
			}
			createParams.ShortName = genName
		}
		ret, err := h.Queries.CreateShorts(ctxForDB(c), createParams)
		if err != nil {
			if isShortNameConflict(err) {
				if params.ShortName != "" {
					conflict(c, ErrCodeAlreadyExists)
					return
				}
				continue
			}
			internalServerError(c)
			return
		}
		ret.ShortUrl = h.prepareItemUrl(ret.ShortUrl)
		c.JSON(http.StatusCreated, ret)
		return
	}
}

// isShortNameConflict сообщает, что вставка не выполнена из-за конфликта по short_name.
// CreateShorts использует ON CONFLICT DO NOTHING, поэтому при конфликте возвращается
// sql.ErrNoRows; проверка PgError 23505 оставлена на случай нарушения уникального ограничения.
func isShortNameConflict(err error) bool {
	if errors.Is(err, sql.ErrNoRows) {
		return true
	}
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (h *ShortHandler) Get(c *gin.Context) {
	id, err := h.parseID(c)
	if err != nil {
		badRequest(c, ErrInvalidID)
		return
	}
	ret, err := h.Queries.GetShort(ctxForDB(c), id)
	if err != nil {
		handleDBError(c, err)
		return
	}
	ret.ShortUrl = h.prepareItemUrl(ret.ShortUrl)
	c.JSON(http.StatusOK, ret)
}

func (h *ShortHandler) List(c *gin.Context) {
	var start int32 = 0
	var end int32 = 10
	rng := c.Query("range")
	if rng != "" {
		if _, err := fmt.Sscanf(c.Query("range"), "[%d,%d]", &start, &end); err != nil {
			badRequest(c, ErrInvalidRange)
			return
		}
	}

	limit := end - start
	offset := start

	if limit <= 0 || offset < 0 {
		badRequest(c, ErrInvalidRange)
		return
	}

	ret, err := h.Queries.ListShorts(ctxForDB(c), db.ListShortsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		handleDBError(c, err)
		return
	}

	total, err := h.Queries.GetTotalShorts(ctxForDB(c))
	if err != nil {
		handleDBError(c, err)
		return
	}

	first := int(offset)
	last := max(first, first+len(ret)-1)
	c.Header("Content-Range", fmt.Sprintf("shorts %d-%d/%d", first, last, total))

	for k, v := range ret {
		ret[k].ShortUrl = h.prepareItemUrl(v.ShortUrl)
	}
	c.JSON(http.StatusOK, ret)
}

func (h *ShortHandler) Update(c *gin.Context) {
	id, err := h.parseID(c)
	if err != nil {
		badRequest(c, ErrInvalidID)
		return
	}

	params, ok := h.parseAndValidateParams(c)

	if !ok {
		badRequest(c, ErrInvalidParameters)
		return
	}

	updateObj := db.UpdateShortParams{
		ID:          id,
		ShortName:   params.ShortName,
		OriginalUrl: params.OriginalUrl,
	}

	for {
		if params.ShortName == "" {
			genName, err := generateShortUrl()
			if err != nil {
				internalServerError(c)
				return
			}
			updateObj.ShortName = genName
		}
		ret, err := h.Queries.UpdateShort(ctxForDB(c), updateObj)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				if params.ShortName != "" {
					conflict(c, ErrCodeAlreadyExists)
					return
				} else {
					continue
				}
			}
			handleDBError(c, err)
			return
		} else {
			ret.ShortUrl = h.prepareItemUrl(ret.ShortUrl)
			c.JSON(http.StatusOK, ret)
			return
		}
	}
}

func (h *ShortHandler) Delete(c *gin.Context) {
	id, err := h.parseID(c)
	if err != nil {
		badRequest(c, ErrInvalidID)
		return
	}
	err = h.Queries.DeleteShort(ctxForDB(c), id)
	if err != nil {
		handleDBError(c, err)
	}
	c.Status(http.StatusNoContent)
}

func (h *ShortHandler) parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidID
	}
	return id, nil
}

func (h *ShortHandler) parseAndValidateParams(c *gin.Context) (ShortParams, bool) {
	var params ShortParams

	if err := c.ShouldBindJSON(&params); err != nil {
		badRequest(c, err)
		return ShortParams{}, false
	}

	params.ShortName = strings.TrimSpace(params.ShortName)
	params.OriginalUrl = strings.TrimSpace(params.OriginalUrl)

	if !isValidUrl(params.OriginalUrl) {
		badRequest(c, ErrInvalidUrl)
		return ShortParams{}, false
	}

	return params, true
}

func isValidUrl(uri string) bool {
	u, err := url.ParseRequestURI(uri)
	if err != nil {
		return false
	}
	if u.Scheme == "" || u.Host == "" {
		return false
	}
	valid := map[string]bool{"http": true, "https": true}
	return valid[u.Scheme]
}

func generateShortUrl() (string, error) {
	chars := "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	length := 8
	b := make([]byte, length)
	charsMax := big.NewInt(int64(len(chars)))

	for i := range b {
		n, err := rand.Int(rand.Reader, charsMax)
		if err != nil {
			return "", err
		}
		b[i] = chars[n.Int64()]
	}
	return string(b), nil
}

func (h *ShortHandler) prepareItemUrl(shortUrl string) string {
	if h.BaseUrl == "" {
		return shortUrl
	}
	return h.BaseUrl + shortUrl
}
