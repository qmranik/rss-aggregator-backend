package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/qmranik/rss-aggregator-backend/internal/auth"
)

func TestBriefingRequiresAuthentication(t *testing.T) {
	cfg := &ApiConfig{Auth: &auth.Authenticator{}}
	request := httptest.NewRequest(http.MethodGet, "/v1/briefing", nil)
	response := httptest.NewRecorder()

	cfg.Auth.MiddlewareAuth(cfg.HandlerBriefingGet)(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}
