package handlers_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	db "np-shortcutter/db/generated"
	"np-shortcutter/internal/config"
	"np-shortcutter/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

const testBaseUrl = "http://localhost:8080/r/"

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

// fakeQueries реализует handlers.ShortQueries, подменяя обращения к БД в тестах.
type fakeQueries struct {
	createShorts func(ctx context.Context, arg db.CreateShortsParams) (db.CreateShortsRow, error)
	getShort     func(ctx context.Context, id int64) (db.GetShortRow, error)
	listShorts   func(ctx context.Context, arg db.ListShortsParams) ([]db.ListShortsRow, error)
	getTotal     func(ctx context.Context) (int64, error)
	updateShort  func(ctx context.Context, arg db.UpdateShortParams) (db.UpdateShortRow, error)
	deleteShort  func(ctx context.Context, id int64) error
}

func (f *fakeQueries) CreateShorts(ctx context.Context, arg db.CreateShortsParams) (db.CreateShortsRow, error) {
	return f.createShorts(ctx, arg)
}

func (f *fakeQueries) GetShort(ctx context.Context, id int64) (db.GetShortRow, error) {
	return f.getShort(ctx, id)
}

func (f *fakeQueries) ListShorts(ctx context.Context, arg db.ListShortsParams) ([]db.ListShortsRow, error) {
	return f.listShorts(ctx, arg)
}

func (f *fakeQueries) GetTotalShorts(ctx context.Context) (int64, error) {
	return f.getTotal(ctx)
}

func (f *fakeQueries) UpdateShort(ctx context.Context, arg db.UpdateShortParams) (db.UpdateShortRow, error) {
	return f.updateShort(ctx, arg)
}

func (f *fakeQueries) DeleteShort(ctx context.Context, id int64) error {
	return f.deleteShort(ctx, id)
}

func newServer(q handlers.ShortQueries) *gin.Engine {
	r := gin.New()
	h := handlers.NewShortHandler(q, testBaseUrl)
	h.Register(r.Group("/api/links"))
	return r
}

func doRequest(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreate_Success(t *testing.T) {
	t.Parallel()

	var gotArg db.CreateShortsParams
	q := &fakeQueries{
		createShorts: func(_ context.Context, arg db.CreateShortsParams) (db.CreateShortsRow, error) {
			gotArg = arg
			return db.CreateShortsRow{
				ID:          1,
				OriginalUrl: arg.OriginalUrl,
				ShortName:   arg.ShortName,
				ShortUrl:    arg.ShortName,
			}, nil
		},
	}

	w := doRequest(newServer(q), http.MethodPost, "/api/links",
		`{"short_name":"abc123","original_url":"https://example.com"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusCreated, w.Body.String())
	}
	if gotArg.ShortName != "abc123" || gotArg.OriginalUrl != "https://example.com" {
		t.Errorf("unexpected create args: %+v", gotArg)
	}

	var resp struct {
		ID       int64  `json:"id"`
		ShortUrl string `json:"short_url"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if want := testBaseUrl + "abc123"; resp.ShortUrl != want {
		t.Errorf("short_url = %q, want %q", resp.ShortUrl, want)
	}
}

func TestCreate_InvalidParams(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"invalid json":         `{`,
		"short name too short": `{"short_name":"ab","original_url":"https://example.com"}`,
		"unsupported scheme":   `{"short_name":"abcdef","original_url":"ftp://example.com/file"}`,
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			q := &fakeQueries{
				createShorts: func(context.Context, db.CreateShortsParams) (db.CreateShortsRow, error) {
					t.Fatal("CreateShorts must not be called for invalid params")
					return db.CreateShortsRow{}, nil
				},
			}

			w := doRequest(newServer(q), http.MethodPost, "/api/links", body)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}
}

func TestCreate_Conflict(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		createShorts: func(context.Context, db.CreateShortsParams) (db.CreateShortsRow, error) {
			return db.CreateShortsRow{}, &pgconn.PgError{Code: "23505"}
		},
	}

	w := doRequest(newServer(q), http.MethodPost, "/api/links",
		`{"short_name":"abc123","original_url":"https://example.com"}`)

	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestGet_Success(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		getShort: func(_ context.Context, id int64) (db.GetShortRow, error) {
			if id != 5 {
				t.Errorf("id = %d, want 5", id)
			}
			return db.GetShortRow{
				ID:          5,
				OriginalUrl: "https://example.com",
				ShortName:   "abc123",
				ShortUrl:    "abc123",
			}, nil
		},
	}

	w := doRequest(newServer(q), http.MethodGet, "/api/links/5", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		ID       int64  `json:"id"`
		ShortUrl string `json:"short_url"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if want := testBaseUrl + "abc123"; resp.ShortUrl != want {
		t.Errorf("short_url = %q, want %q", resp.ShortUrl, want)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		getShort: func(context.Context, int64) (db.GetShortRow, error) {
			return db.GetShortRow{}, sql.ErrNoRows
		},
	}

	w := doRequest(newServer(q), http.MethodGet, "/api/links/5", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestGet_InvalidID(t *testing.T) {
	t.Parallel()

	w := doRequest(newServer(&fakeQueries{}), http.MethodGet, "/api/links/not-a-number", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestList_Success(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		listShorts: func(context.Context, db.ListShortsParams) ([]db.ListShortsRow, error) {
			return []db.ListShortsRow{
				{ID: 1, OriginalUrl: "https://a.example", ShortName: "aaaaaa", ShortUrl: "aaaaaa"},
				{ID: 2, OriginalUrl: "https://b.example", ShortName: "bbbbbb", ShortUrl: "bbbbbb"},
			}, nil
		},
		getTotal: func(context.Context) (int64, error) {
			return 2, nil
		},
	}

	w := doRequest(newServer(q), http.MethodGet, "/api/links", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Header().Get("Content-Range"), "shorts 0-1/2"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}

	var resp []struct {
		ID       int64  `json:"id"`
		ShortUrl string `json:"short_url"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp) != 2 {
		t.Fatalf("len(resp) = %d, want 2", len(resp))
	}
	if want := testBaseUrl + "aaaaaa"; resp[0].ShortUrl != want {
		t.Errorf("resp[0].short_url = %q, want %q", resp[0].ShortUrl, want)
	}
}

func TestList_Error(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		listShorts: func(context.Context, db.ListShortsParams) ([]db.ListShortsRow, error) {
			return nil, errors.New("db is down")
		},
	}

	w := doRequest(newServer(q), http.MethodGet, "/api/links", "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusInternalServerError, w.Body.String())
	}
}

func TestList_TotalError(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		listShorts: func(context.Context, db.ListShortsParams) ([]db.ListShortsRow, error) {
			return nil, nil
		},
		getTotal: func(context.Context) (int64, error) {
			return 0, errors.New("db is down")
		},
	}

	w := doRequest(newServer(q), http.MethodGet, "/api/links", "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusInternalServerError, w.Body.String())
	}
}

func TestList_WithRange(t *testing.T) {
	t.Parallel()

	var gotParams db.ListShortsParams
	q := &fakeQueries{
		listShorts: func(_ context.Context, arg db.ListShortsParams) ([]db.ListShortsRow, error) {
			gotParams = arg
			return []db.ListShortsRow{
				{ID: 6, OriginalUrl: "https://c.example", ShortName: "cccccc", ShortUrl: "cccccc"},
			}, nil
		},
		getTotal: func(context.Context) (int64, error) {
			return 10, nil
		},
	}

	w := doRequest(newServer(q), http.MethodGet, "/api/links?range=%5B5%2C10%5D", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if gotParams.Limit != 5 || gotParams.Offset != 5 {
		t.Errorf("params = %+v, want {Limit:5 Offset:5}", gotParams)
	}
	if got, want := w.Header().Get("Content-Range"), "shorts 5-5/10"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}
}

func TestUpdate_Success(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		updateShort: func(_ context.Context, arg db.UpdateShortParams) (db.UpdateShortRow, error) {
			if arg.ID != 7 {
				t.Errorf("id = %d, want 7", arg.ID)
			}
			return db.UpdateShortRow{
				ID:          arg.ID,
				OriginalUrl: arg.OriginalUrl,
				ShortName:   arg.ShortName,
				ShortUrl:    arg.ShortName,
			}, nil
		},
	}

	w := doRequest(newServer(q), http.MethodPut, "/api/links/7",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestUpdate_NotFound(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		updateShort: func(context.Context, db.UpdateShortParams) (db.UpdateShortRow, error) {
			return db.UpdateShortRow{}, sql.ErrNoRows
		},
	}

	w := doRequest(newServer(q), http.MethodPut, "/api/links/7",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestUpdate_InvalidID(t *testing.T) {
	t.Parallel()

	w := doRequest(newServer(&fakeQueries{}), http.MethodPut, "/api/links/not-a-number",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestUpdate_Conflict(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		updateShort: func(context.Context, db.UpdateShortParams) (db.UpdateShortRow, error) {
			return db.UpdateShortRow{}, &pgconn.PgError{Code: "23505"}
		},
	}

	w := doRequest(newServer(q), http.MethodPut, "/api/links/7",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestDelete_Success(t *testing.T) {
	t.Parallel()

	called := false
	q := &fakeQueries{
		deleteShort: func(_ context.Context, id int64) error {
			called = true
			if id != 9 {
				t.Errorf("id = %d, want 9", id)
			}
			return nil
		},
	}

	w := doRequest(newServer(q), http.MethodDelete, "/api/links/9", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if !called {
		t.Error("DeleteShort was not called")
	}
}

func TestDelete_InvalidID(t *testing.T) {
	t.Parallel()

	w := doRequest(newServer(&fakeQueries{}), http.MethodDelete, "/api/links/not-a-number", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestDelete_Error(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		deleteShort: func(context.Context, int64) error {
			return errors.New("db is down")
		},
	}

	w := doRequest(newServer(q), http.MethodDelete, "/api/links/9", "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusInternalServerError, w.Body.String())
	}
}

func TestGet_EmptyBaseUrl(t *testing.T) {
	t.Parallel()

	q := &fakeQueries{
		getShort: func(context.Context, int64) (db.GetShortRow, error) {
			return db.GetShortRow{
				ID:          1,
				OriginalUrl: "https://example.com",
				ShortName:   "abc123",
				ShortUrl:    "abc123",
			}, nil
		},
	}

	r := gin.New()
	h := handlers.NewShortHandler(q, "")
	h.Register(r.Group("/api/links"))

	w := doRequest(r, http.MethodGet, "/api/links/1", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		ShortUrl string `json:"short_url"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ShortUrl != "abc123" {
		t.Errorf("short_url = %q, want %q", resp.ShortUrl, "abc123")
	}
}

func TestSetupRouter_NoRoute(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{Url: "http://localhost:8080", Sentry_DSN: ""}
	r := handlers.SetupRouter(cfg, nil)

	w := doRequest(r, http.MethodGet, "/does-not-exist", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}

	var resp struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error != "Not Found" {
		t.Errorf("error = %q, want %q", resp.Error, "Not Found")
	}
}
