package util

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/githubauth"
)

func TestResolveGitHubTokenIgnoresAmbientEnv(t *testing.T) {
	t.Cleanup(func() { githubauth.SetToken("") })
	t.Setenv("GITHUB_TOKEN", "primary-token")
	t.Setenv("github_token", "lower-token")
	t.Setenv("GITSTORE_GIT_TOKEN", "gitstore-token")
	t.Setenv("GITSTORE_GIT_URL", "https://github.com/example/repo.git")

	if got := ResolveGitHubToken(); got != "" {
		t.Fatalf("ResolveGitHubToken() = %q, want empty when no explicit token configured", got)
	}

	githubauth.SetToken(" explicit-token ")
	if got := ResolveGitHubToken(); got != "explicit-token" {
		t.Fatalf("ResolveGitHubToken() = %q, want %q", got, "explicit-token")
	}
}
