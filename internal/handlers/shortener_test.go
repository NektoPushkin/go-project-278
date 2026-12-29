package handlers_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	db "np-shortcutter/db/generated"
	"np-shortcutter/internal/config"
	"np-shortcutter/internal/handlers"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	testBaseUrl = "http://localhost:8080/r/"
	testDSNEnv  = "TEST_DATABASE_URL"
)

// testDB — соединение с тестовой БД, инициализируется в TestMain.
var testDB *sql.DB

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	dsn := os.Getenv(testDSNEnv)
	if dsn == "" {
		fmt.Fprintf(os.Stderr, "FAIL: %s is not set — database integration tests require a PostgreSQL DSN\n", testDSNEnv)
		os.Exit(1)
	}

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open database: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := database.PingContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ping database: %v\n", err)
		os.Exit(1)
	}
	if err := migrate(database); err != nil {
		fmt.Fprintf(os.Stderr, "apply migrations: %v\n", err)
		os.Exit(1)
	}

	testDB = database
	code := m.Run()
	_ = database.Close()
	os.Exit(code)
}

// migrate применяет миграции тем же инструментом (goose) и той же версией, что и
// при деплое в bin/run.sh, — чтобы схема в тестах и в проде совпадала.
func migrate(database *sql.DB) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	goose.SetLogger(goose.NopLogger())

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return errors.New("cannot locate test file")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "db", "migrations")

	if err := goose.Up(database, dir); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}

func newEnv(t *testing.T, baseUrl string) (*gin.Engine, *db.Queries) {
	t.Helper()

	tx, err := testDB.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })

	queries := db.New(tx)
	h := handlers.NewShortHandler(queries, baseUrl)

	r := gin.New()
	h.Register(r.Group("/api/links"))
	return r, queries
}

func seed(t *testing.T, queries *db.Queries, name, originalUrl string) int64 {
	t.Helper()

	row, err := queries.CreateShorts(t.Context(), db.CreateShortsParams{
		ShortName:   name,
		OriginalUrl: originalUrl,
	})
	if err != nil {
		t.Fatalf("seed %q: %v", name, err)
	}
	return row.ID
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

func decode(t *testing.T, w *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, w.Body.String())
	}
}

func TestCreate_Success(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodPost, "/api/links",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusCreated, w.Body.String())
	}

	var resp struct {
		ID          int64  `json:"id"`
		ShortName   string `json:"short_name"`
		OriginalUrl string `json:"original_url"`
		ShortUrl    string `json:"short_url"`
	}
	decode(t, w, &resp)

	if resp.ID == 0 {
		t.Error("id is zero")
	}
	if resp.ShortName != "abc123" || resp.OriginalUrl != "https://example.com" {
		t.Errorf("unexpected body: %+v", resp)
	}
	if want := testBaseUrl + "abc123"; resp.ShortUrl != want {
		t.Errorf("short_url = %q, want %q", resp.ShortUrl, want)
	}
}

func TestCreate_InvalidParams(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	cases := map[string]struct {
		body       string
		wantStatus int
		wantField  string
	}{
		"invalid json": {
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		"short name too short": {
			body:       `{"short_name":"ab","original_url":"https://example.com"}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantField:  "short_name",
		},
		"short name too long": {
			body:       `{"short_name":"abcdefghijklmnopqrstuvwxyz0123456789","original_url":"https://example.com"}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantField:  "short_name",
		},
		"unsupported scheme": {
			body:       `{"short_name":"abcdef","original_url":"ftp://example.com/file"}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantField:  "original_url",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			w := doRequest(r, http.MethodPost, "/api/links", tc.body)
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			if tc.wantField == "" {
				return
			}

			var resp struct {
				Errors map[string]string `json:"errors"`
			}
			decode(t, w, &resp)

			msg, ok := resp.Errors[tc.wantField]
			if !ok {
				t.Fatalf("errors[%q] missing; body=%s", tc.wantField, w.Body.String())
			}
			if msg == "" {
				t.Errorf("errors[%q] is empty", tc.wantField)
			}
		})
	}
}

func TestCreate_Conflict(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)
	body := `{"short_name":"abc123","original_url":"https://example.com"}`

	if w := doRequest(r, http.MethodPost, "/api/links", body); w.Code != http.StatusCreated {
		t.Fatalf("first create status = %d, want %d; body=%s", w.Code, http.StatusCreated, w.Body.String())
	}

	w := doRequest(r, http.MethodPost, "/api/links", body)
	if w.Code != http.StatusConflict {
		t.Fatalf("second create status = %d, want %d; body=%s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestGet_Success(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, testBaseUrl)
	id := seed(t, queries, "abc123", "https://example.com")

	w := doRequest(r, http.MethodGet, fmt.Sprintf("/api/links/%d", id), "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		ID       int64  `json:"id"`
		ShortUrl string `json:"short_url"`
	}
	decode(t, w, &resp)

	if resp.ID != id {
		t.Errorf("id = %d, want %d", resp.ID, id)
	}
	if want := testBaseUrl + "abc123"; resp.ShortUrl != want {
		t.Errorf("short_url = %q, want %q", resp.ShortUrl, want)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodGet, "/api/links/9223372036854775807", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestGet_InvalidID(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodGet, "/api/links/not-a-number", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestGet_EmptyBaseUrl(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, "")
	id := seed(t, queries, "abc123", "https://example.com")

	w := doRequest(r, http.MethodGet, fmt.Sprintf("/api/links/%d", id), "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		ShortUrl string `json:"short_url"`
	}
	decode(t, w, &resp)
	if resp.ShortUrl != "abc123" {
		t.Errorf("short_url = %q, want %q", resp.ShortUrl, "abc123")
	}
}

func TestList_Success(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, testBaseUrl)
	seed(t, queries, "aaaaaa", "https://a.example")
	seed(t, queries, "bbbbbb", "https://b.example")

	w := doRequest(r, http.MethodGet, "/api/links", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Header().Get("Content-Range"), "links 0-1/2"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}

	var resp []struct {
		ID        int64  `json:"id"`
		ShortName string `json:"short_name"`
		ShortUrl  string `json:"short_url"`
	}
	decode(t, w, &resp)

	if len(resp) != 2 {
		t.Fatalf("len(resp) = %d, want 2", len(resp))
	}
	// По умолчанию сортировка по id DESC, поэтому первым идёт более новый bbbbbb.
	if resp[0].ShortName != "bbbbbb" || resp[1].ShortName != "aaaaaa" {
		t.Errorf("unexpected order: %+v", resp)
	}
	if want := testBaseUrl + "bbbbbb"; resp[0].ShortUrl != want {
		t.Errorf("short_url = %q, want %q", resp[0].ShortUrl, want)
	}
}

func TestList_WithRange(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, testBaseUrl)
	seed(t, queries, "aaaaaa", "https://a.example")
	seed(t, queries, "bbbbbb", "https://b.example")
	seed(t, queries, "cccccc", "https://c.example")

	w := doRequest(r, http.MethodGet, "/api/links?range=%5B1%2C2%5D", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	// range инклюзивный: [1,2] даёт два элемента (offset=1, limit=2).
	if got, want := w.Header().Get("Content-Range"), "links 1-2/3"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}

	var resp []struct {
		ShortName string `json:"short_name"`
	}
	decode(t, w, &resp)

	// id DESC: cccccc, bbbbbb, aaaaaa → со смещением 1 это bbbbbb, aaaaaa.
	if len(resp) != 2 || resp[0].ShortName != "bbbbbb" || resp[1].ShortName != "aaaaaa" {
		t.Errorf("resp = %+v, want [bbbbbb aaaaaa]", resp)
	}
}

func TestList_InvalidRange(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	cases := map[string]string{
		"not a range": "/api/links?range=abc",
		"reversed":    "/api/links?range=%5B10%2C5%5D",
	}

	for name, path := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			w := doRequest(r, http.MethodGet, path, "")
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}
}

func TestUpdate_Success(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, testBaseUrl)
	id := seed(t, queries, "abc123", "https://example.com")

	w := doRequest(r, http.MethodPut, fmt.Sprintf("/api/links/%d", id),
		`{"short_name":"xyz789","original_url":"https://updated.example"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		ShortName   string `json:"short_name"`
		OriginalUrl string `json:"original_url"`
	}
	decode(t, w, &resp)

	if resp.ShortName != "xyz789" || resp.OriginalUrl != "https://updated.example" {
		t.Errorf("unexpected body: %+v", resp)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodPut, "/api/links/9223372036854775807",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestUpdate_InvalidID(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodPut, "/api/links/not-a-number",
		`{"short_name":"abc123","original_url":"https://example.com"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestUpdate_Conflict(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, testBaseUrl)
	id := seed(t, queries, "abc123", "https://a.example")
	seed(t, queries, "def456", "https://b.example")

	w := doRequest(r, http.MethodPut, fmt.Sprintf("/api/links/%d", id),
		`{"short_name":"def456","original_url":"https://a.example"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestDelete_Success(t *testing.T) {
	t.Parallel()
	r, queries := newEnv(t, testBaseUrl)
	id := seed(t, queries, "abc123", "https://example.com")

	w := doRequest(r, http.MethodDelete, fmt.Sprintf("/api/links/%d", id), "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}

	w = doRequest(r, http.MethodGet, fmt.Sprintf("/api/links/%d", id), "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("after delete status = %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestDelete_InvalidID(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodDelete, "/api/links/not-a-number", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestDelete_NotFound(t *testing.T) {
	t.Parallel()
	r, _ := newEnv(t, testBaseUrl)

	w := doRequest(r, http.MethodDelete, "/api/links/999999", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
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
	decode(t, w, &resp)
	if resp.Error != "Not Found" {
		t.Errorf("error = %q, want %q", resp.Error, "Not Found")
	}
}
