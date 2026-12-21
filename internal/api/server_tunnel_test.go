package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

func TestWebsocketTunnelDisabled(t *testing.T) {
	cfg := &config.Config{
		SDKConfig: config.SDKConfig{
			APIKeys: []string{"test-key"},
		},
	}
	srv := NewServer(cfg, nil, nil, "")
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodOptions} {
		req := httptest.NewRequest(method, "/v1/tunnel", nil)
		req.Header.Set("Authorization", "Bearer test-key")
		rec := httptest.NewRecorder()
		srv.engine.ServeHTTP(rec, req)
		if method == http.MethodOptions {
			if rec.Code != http.StatusNoContent {
				t.Fatalf("%s /v1/tunnel status = %d, want %d", method, rec.Code, http.StatusNoContent)
			}
			continue
		}
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s /v1/tunnel status = %d, want %d", method, rec.Code, http.StatusNotFound)
		}
	}
}
