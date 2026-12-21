package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	proxyconfig "github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

// TestConfigV8ETagExposedForCORS covers issue #6666 through the real server:
// a cross-origin management page must be able to read the ETag that the v8
// config endpoints return, otherwise the GET -> If-Match flow cannot run.
func TestConfigV8ETagExposedForCORS(t *testing.T) {
	t.Setenv("MANAGEMENT_PASSWORD", "test-management-key")

	server := newTestServer(t)
	if err := os.WriteFile(server.configFilePath, []byte("config-version: 8\nserver: {port: 8317}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := proxyconfig.LoadConfig(server.configFilePath)
	if err != nil {
		t.Fatal(err)
	}
	server.cfgMu.Lock()
	server.cfg = cfg
	server.cfgMu.Unlock()
	server.mgmt.SetConfig(cfg)

	do := func(method, body, ifMatch string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/v8/management/config.yaml", strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Origin", "http://127.0.0.1:5173")
		req.Header.Set("Authorization", "Bearer test-management-key")
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		recorder := httptest.NewRecorder()
		server.engine.ServeHTTP(recorder, req)
		return recorder
	}
	wantETagNoCORS := func(recorder *httptest.ResponseRecorder, status int) string {
		t.Helper()
		if recorder.Code != status {
			t.Fatalf("status = %d, want %d body=%s", recorder.Code, status, recorder.Body.String())
		}
		if acao := recorder.Header().Get("Access-Control-Allow-Origin"); acao != "" {
			t.Fatalf("management endpoint must not emit Access-Control-Allow-Origin, got %q", acao)
		}
		etag := recorder.Header().Get("ETag")
		if etag == "" {
			t.Fatal("response is missing ETag")
		}
		return etag
	}

	etag := wantETagNoCORS(do(http.MethodGet, "", ""), http.StatusOK)
	wantETagNoCORS(do(http.MethodPut, "config-version: 8\n", `"stale"`), http.StatusPreconditionFailed)
	wantETagNoCORS(do(http.MethodPut, "config-version: 8\nserver: {port: 8318}\n", etag), http.StatusOK)
}

func TestConfigV8RawYAMLThroughServer(t *testing.T) {
	t.Setenv("MANAGEMENT_PASSWORD", "test-management-key")

	server := newTestServer(t)
	raw := "# Exact stored file\nport: 8317\nlegacy-custom: {enabled: true}\n"
	if errWrite := os.WriteFile(server.configFilePath, []byte(raw), 0o600); errWrite != nil {
		t.Fatal(errWrite)
	}
	cfg, errLoad := proxyconfig.LoadConfig(server.configFilePath)
	if errLoad != nil {
		t.Fatal(errLoad)
	}
	server.cfgMu.Lock()
	server.cfg = cfg
	server.cfgMu.Unlock()
	server.mgmt.SetConfig(cfg)

	// Unauthenticated local raw read must still be rejected with 401.
	unauthReq := httptest.NewRequest(http.MethodGet, "/v8/management/config.yaml?raw=true", nil)
	unauthReq.RemoteAddr = "127.0.0.1:12345"
	unauthRec := httptest.NewRecorder()
	server.engine.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated raw GET status = %d, want 401", unauthRec.Code)
	}

	// Authenticated local raw read returns exact bytes with ETag and Server ID, without CORS headers.
	req := httptest.NewRequest(http.MethodGet, "/v8/management/config.yaml?raw=true", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	req.Header.Set("Authorization", "Bearer test-management-key")
	rec := httptest.NewRecorder()
	server.engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated raw GET status = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	disk, errRead := os.ReadFile(server.configFilePath)
	if errRead != nil {
		t.Fatal(errRead)
	}
	if rec.Body.String() != string(disk) {
		t.Fatalf("raw GET body mismatch:\ngot:  %q\nwant: %q", rec.Body.String(), string(disk))
	}
	if gotETag, wantETag := rec.Header().Get("ETag"), `"`+proxyconfig.ComputeSourceHash(disk)+`"`; gotETag != wantETag {
		t.Fatalf("raw GET ETag = %q, want %q", gotETag, wantETag)
	}
	if gotID := rec.Header().Get(testServerIDHeader); gotID != cfg.ServerID {
		t.Fatalf("raw GET %s = %q, want %q", testServerIDHeader, gotID, cfg.ServerID)
	}
	if acao := rec.Header().Get("Access-Control-Allow-Origin"); acao != "" {
		t.Fatalf("management raw GET must not emit Access-Control-Allow-Origin, got %q", acao)
	}

	// Home mode disables local management routes including raw config reads.
	homeCfg := cfg.CloneForRuntime()
	homeCfg.Home.Enabled = true
	server.cfgMu.Lock()
	server.cfg = homeCfg
	server.cfgMu.Unlock()
	homeReq := httptest.NewRequest(http.MethodGet, "/v8/management/config.yaml?raw=true", nil)
	homeReq.Header.Set("Authorization", "Bearer test-management-key")
	homeRec := httptest.NewRecorder()
	server.engine.ServeHTTP(homeRec, homeReq)
	if homeRec.Code != http.StatusNotFound {
		t.Fatalf("home mode raw GET status = %d, want 404", homeRec.Code)
	}
}
