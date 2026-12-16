package main

import (
	"net/http"
	"net/http/httptest"
	"np-shortcutter/internal/config"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPingRoute(t *testing.T) {
	t.Parallel()
	cfg, _ := config.Load()
	router := setupRouter(cfg)

	w := httptest.NewRecorder()
	ctx := t.Context()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "/ping", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "pong", w.Body.String())
}
