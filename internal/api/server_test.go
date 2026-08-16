package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/driftctl/driftctl/internal/config"
)

func TestNewServerRegistersDashboardAndStaticRoutes(t *testing.T) {
	server := NewServer(config.APIConfig{}, nil, nil, nil)

	request := httptest.NewRequest(http.MethodPost, "/static/app.js", nil)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /static/app.js returned %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
