package cliproxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/misc"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/runtime/executor/helps"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/config"
)

func TestServiceStartModelCatalogUpdatersDoesNotPollVersionEndpoints(t *testing.T) {
	registry.SetLocalModelCatalogs(true)
	restoreCache := misc.SetAntigravityVersionCacheForTest("", time.Time{})
	defer restoreCache()

	var manifestHits atomic.Int32
	manifestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		manifestHits.Add(1)
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write([]byte("version: 2.41.0\n"))
	}))
	defer manifestServer.Close()

	var xaiHits atomic.Int32
	xaiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		xaiHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"1.0.99"}`))
	}))
	defer xaiServer.Close()

	restoreManifestURL := misc.OverrideAntigravityHubManifestURLForTest(manifestServer.URL)
	defer restoreManifestURL()
	restoreXAIURL := helps.OverrideXAINPMRegistryURLForTest(xaiServer.URL)
	defer restoreXAIURL()

	s := &Service{
		cfg: &config.Config{
			SDKConfig: config.SDKConfig{
				ProxyURL: "direct",
			},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s.startModelCatalogUpdaters(ctx)

	if got := manifestHits.Load(); got != 0 {
		t.Fatalf("antigravity manifest endpoint received %d requests, want 0", got)
	}
	if got := xaiHits.Load(); got != 0 {
		t.Fatalf("xai npm endpoint received %d requests, want 0", got)
	}
}
