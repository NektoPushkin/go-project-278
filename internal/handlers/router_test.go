package handlers_test

/*

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"np-shortcutter/internal/config"
	"np-shortcutter/internal/handler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain выполняется один раз на весь пакет до запуска тестов.
func TestMain(m *testing.M) {
	if err := os.Unsetenv("SENTRY_DSN"); err != nil {
		log.Fatalf("failed to unset SENTRY_DSN: %v", err)
	}

	os.Exit(m.Run())
}
func TestPingRoute(t *testing.T) {
	t.Parallel()
	cfg, _ := config.Load()
	router := handler.SetupRouter(cfg)

	w := httptest.NewRecorder()
	ctx := t.Context()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/ping", nil)
	require.NoError(t, err)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "pong", w.Body.String())
}

func TestPanicRoute(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load()
	require.NoError(t, err)
	router := handler.SetupRouter(cfg)
	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "/debug/panic", nil)
	require.NoError(t, err)

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
*/
