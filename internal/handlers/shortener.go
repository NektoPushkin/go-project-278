package handlers

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	db "np-shortcutter/db/generated"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgconn"
)

// validate — общий экземпляр validator/v10 для проверки входных параметров.
// В сообщениях об ошибках используются имена полей из json-тегов.
var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, _ := strings.Cut(fld.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})
	return v
}

type ShortParams struct {
	ShortName   string `json:"short_name" validate:"omitempty,alphanum,min=3,max=32"`
	OriginalUrl string `json:"original_url" validate:"required,http_url"`
}

type ShortHandler struct {
	Queries *db.Queries
	BaseUrl string
}

func NewShortHandler(queries *db.Queries, baseUrl string) *ShortHandler {
	return &ShortHandler{Queries: queries, BaseUrl: baseUrl}
}

func (h *ShortHandler) Register(rg *gin.RouterGroup) {
	rg.POST("", h.Create)
	rg.GET("/:id", h.Get)
	rg.GET("", h.List)
	rg.PUT("/:id", h.Update)
	rg.DELETE("/:id", h.Delete)
}

func (h *ShortHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	params, ok := h.parseAndValidateParams(c)

	if !ok {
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
				internalServerError(c, err)
				return
			}
			createParams.ShortName = genName
		}
		ret, err := h.Queries.CreateShorts(ctx, createParams)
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
			internalServerError(c, err)
			return
		} else {
			ret.ShortUrl = h.prepareItemUrl(ret.ShortUrl)
			c.JSON(http.StatusCreated, ret)
			return
		}
	}
}

func (h *ShortHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()
	id, err := h.parseID(c)
	if err != nil {
		badRequest(c, ErrInvalidID)
		return
	}
	ret, err := h.Queries.GetShort(ctx, id)
	if err != nil {
		handleDBError(c, err)
		return
	}
	ret.ShortUrl = h.prepareItemUrl(ret.ShortUrl)
	c.JSON(http.StatusOK, ret)
}

func (h *ShortHandler) List(c *gin.Context) {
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

	ret, err := h.Queries.ListShorts(ctx, db.ListShortsParams{
		Limit:     limit,
		Offset:    offset,
		SortOrder: order_dir,
		SortBy:    order_by,
	})

	if err != nil {
		handleDBError(c, err)
		return
	}

	total, err := h.Queries.GetTotalShorts(ctx)
	if err != nil {
		handleDBError(c, err)
		return
	}

	first := int(offset)
	last := first + len(ret) - 1
	last = max(last, first)
	c.Header("Content-Range", fmt.Sprintf("links %d-%d/%d", first, last, total))

	for k, v := range ret {
		ret[k].ShortUrl = h.prepareItemUrl(v.ShortUrl)
	}
	c.JSON(http.StatusOK, ret)
}

func (h *ShortHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()
	id, err := h.parseID(c)
	if err != nil {
		badRequest(c, ErrInvalidID)
		return
	}

	params, ok := h.parseAndValidateParams(c)

	if !ok {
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
				internalServerError(c, err)
				return
			}
			updateObj.ShortName = genName
		}
		ret, err := h.Queries.UpdateShort(ctx, updateObj)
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
	ctx := c.Request.Context()
	id, err := h.parseID(c)
	if err != nil {
		badRequest(c, ErrInvalidID)
		return
	}
	err = h.Queries.DeleteShort(ctx, id)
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

	if err := validate.Struct(params); err != nil {
		validationError(c, err)
		return ShortParams{}, false
	}

	return params, true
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
