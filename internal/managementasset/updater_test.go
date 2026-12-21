package managementasset

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureLatestManagementHTMLOnlyChecksLocalFile(t *testing.T) {
	dir := t.TempDir()
	if EnsureLatestManagementHTML(t.Context(), dir, "", "https://github.com/router-for-me/Cli-Proxy-API-Management-Center") {
		t.Fatal("EnsureLatestManagementHTML() = true for missing file, want false (remote downloads disabled)")
	}
	if _, err := os.Stat(filepath.Join(dir, ManagementFileName)); !os.IsNotExist(err) {
		t.Fatalf("expected no file created on disk, stat err = %v", err)
	}

	localPath := filepath.Join(dir, ManagementFileName)
	if err := os.WriteFile(localPath, []byte("<html>local</html>"), 0o600); err != nil {
		t.Fatalf("write local asset: %v", err)
	}
	if !EnsureLatestManagementHTML(t.Context(), dir, "", "") {
		t.Fatal("EnsureLatestManagementHTML() = false for existing local file, want true")
	}
}

func TestStartAutoUpdaterIsNoOp(t *testing.T) {
	dir := t.TempDir()
	StartAutoUpdater(t.Context(), filepath.Join(dir, "config.yaml"))
	if _, err := os.Stat(filepath.Join(dir, "static", ManagementFileName)); !os.IsNotExist(err) {
		t.Fatalf("StartAutoUpdater should not create or download files, stat err = %v", err)
	}
}
