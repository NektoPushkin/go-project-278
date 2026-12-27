package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	db "np-shortcutter/db/generated"
	"np-shortcutter/internal/handlers"

	"github.com/gin-gonic/gin"
)

// newVisitsEnv поднимает RedirectHandler на отдельном роутере поверх транзакции,
// которая откатывается по завершении теста (изоляция через testDB из TestMain).
func newVisitsEnv(t *testing.T) (*gin.Engine, *db.Queries) {
	t.Helper()

	tx, err := testDB.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })

	queries := db.New(tx)
	h := handlers.NewRedirectHandler(queries)

	r := gin.New()
	h.Register(r)
	return r, queries
}

// listVisits возвращает все визиты в текущей транзакции в порядке возрастания id.
func listVisits(t *testing.T, queries *db.Queries) []db.VisitsListRow {
	t.Helper()

	visits, err := queries.VisitsList(t.Context(), db.VisitsListParams{
		Limit:     100,
		Offset:    0,
		SortBy:    "id",
		SortOrder: "ASC",
	})
	if err != nil {
		t.Fatalf("visits list: %v", err)
	}
	return visits
}

func TestRedirect_Success(t *testing.T) {
	t.Parallel()
	r, queries := newVisitsEnv(t)
	id := seed(t, queries, "abc123", "https://example.com")

	w := doRequest(r, http.MethodGet, "/r/abc123", "")
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusFound, w.Body.String())
	}
	if got := w.Header().Get("Location"); got != "https://example.com" {
		t.Errorf("Location = %q, want %q", got, "https://example.com")
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Errorf("Cache-Control = %q, want %q", got, "public, max-age=60")
	}

	visits := listVisits(t, queries)
	if len(visits) != 1 {
		t.Fatalf("len(visits) = %d, want 1", len(visits))
	}
	if visits[0].LinkID != id {
		t.Errorf("link_id = %d, want %d", visits[0].LinkID, id)
	}
	if visits[0].Status != http.StatusFound {
		t.Errorf("status = %d, want %d", visits[0].Status, http.StatusFound)
	}
}

func TestRedirect_NotFound(t *testing.T) {
	t.Parallel()
	r, queries := newVisitsEnv(t)

	w := doRequest(r, http.MethodGet, "/r/does-not-exist", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
	if visits := listVisits(t, queries); len(visits) != 0 {
		t.Errorf("len(visits) = %d, want 0 (404 must not be logged)", len(visits))
	}
}

func TestRedirect_LogsRequestMetadata(t *testing.T) {
	t.Parallel()
	r, queries := newVisitsEnv(t)
	id := seed(t, queries, "abc123", "https://example.com")

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/r/abc123", nil)
	req.Header.Set("User-Agent", "test-agent")
	req.Header.Set("Referer", "https://ref.example")
	req.RemoteAddr = "203.0.113.7:4567"

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusFound, w.Body.String())
	}

	visits := listVisits(t, queries)
	if len(visits) != 1 {
		t.Fatalf("len(visits) = %d, want 1", len(visits))
	}
	v := visits[0]
	if v.LinkID != id {
		t.Errorf("link_id = %d, want %d", v.LinkID, id)
	}
	if v.Ip != "203.0.113.7" {
		t.Errorf("ip = %q, want %q", v.Ip, "203.0.113.7")
	}
	if v.UserAgent != "test-agent" {
		t.Errorf("user_agent = %q, want %q", v.UserAgent, "test-agent")
	}
}

func TestVisitedList_Success(t *testing.T) {
	t.Parallel()
	r, queries := newVisitsEnv(t)
	id := seed(t, queries, "abc123", "https://example.com")

	doRequest(r, http.MethodGet, "/r/abc123", "")
	doRequest(r, http.MethodGet, "/r/abc123", "")

	w := doRequest(r, http.MethodGet, "/api/link_visits", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Header().Get("Content-Range"), "link_visits 0-1/2"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}

	// link_id должен приходить числом, а не объектом {"Int64":...,"Valid":...}.
	var resp []struct {
		ID        int64  `json:"id"`
		LinkID    int64  `json:"link_id"`
		Status    int32  `json:"status"`
		UserAgent string `json:"user_agent"`
	}
	decode(t, w, &resp)

	if len(resp) != 2 {
		t.Fatalf("len(resp) = %d, want 2", len(resp))
	}
	for _, v := range resp {
		if v.LinkID != id {
			t.Errorf("link_id = %d, want %d", v.LinkID, id)
		}
		if v.Status != http.StatusFound {
			t.Errorf("status = %d, want %d", v.Status, http.StatusFound)
		}
	}
}

func TestVisitedList_Empty(t *testing.T) {
	t.Parallel()
	r, _ := newVisitsEnv(t)

	w := doRequest(r, http.MethodGet, "/api/link_visits", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Header().Get("Content-Range"), "link_visits 0-0/0"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}

	var resp []struct {
		LinkID int64 `json:"link_id"`
	}
	decode(t, w, &resp)
	if len(resp) != 0 {
		t.Errorf("len(resp) = %d, want 0", len(resp))
	}
}

func TestVisitedList_WithRange(t *testing.T) {
	t.Parallel()
	r, queries := newVisitsEnv(t)
	id := seed(t, queries, "abc123", "https://example.com")
	for range 3 {
		doRequest(r, http.MethodGet, "/r/abc123", "")
	}

	w := doRequest(r, http.MethodGet, "/api/link_visits?range=%5B1%2C2%5D", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Header().Get("Content-Range"), "link_visits 1-2/3"; got != want {
		t.Errorf("Content-Range = %q, want %q", got, want)
	}

	var resp []struct {
		LinkID int64 `json:"link_id"`
	}
	decode(t, w, &resp)
	if len(resp) != 2 {
		t.Fatalf("len(resp) = %d, want 2", len(resp))
	}
	for _, v := range resp {
		if v.LinkID != id {
			t.Errorf("link_id = %d, want %d", v.LinkID, id)
		}
	}
}

func TestVisitedList_SortByLinkID(t *testing.T) {
	t.Parallel()
	r, queries := newVisitsEnv(t)
	idA := seed(t, queries, "aaaaaa", "https://a.example")
	idB := seed(t, queries, "bbbbbb", "https://b.example")

	doRequest(r, http.MethodGet, "/r/bbbbbb", "")
	doRequest(r, http.MethodGet, "/r/aaaaaa", "")
	doRequest(r, http.MethodGet, "/r/bbbbbb", "")

	w := doRequest(r, http.MethodGet, "/api/link_visits?sort=%5B%22link_id%22%2C%22ASC%22%5D", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp []struct {
		LinkID int64 `json:"link_id"`
	}
	decode(t, w, &resp)
	if len(resp) != 3 {
		t.Fatalf("len(resp) = %d, want 3", len(resp))
	}
	if resp[0].LinkID != idA {
		t.Errorf("resp[0].link_id = %d, want %d", resp[0].LinkID, idA)
	}
	if resp[1].LinkID != idB || resp[2].LinkID != idB {
		t.Errorf("resp[1:].link_id = %d,%d, want %d,%d", resp[1].LinkID, resp[2].LinkID, idB, idB)
	}
}

func TestVisitedList_InvalidRange(t *testing.T) {
	t.Parallel()
	r, _ := newVisitsEnv(t)

	cases := map[string]string{
		"not a range": "/api/link_visits?range=abc",
		"reversed":    "/api/link_visits?range=%5B10%2C5%5D",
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

func TestVisitedList_InvalidSort(t *testing.T) {
	t.Parallel()
	r, _ := newVisitsEnv(t)

	w := doRequest(r, http.MethodGet, "/api/link_visits?sort=abc", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}
