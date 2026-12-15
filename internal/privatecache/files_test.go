package privatecache

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveConfigUsesPrivatePermissionsAndLeavesNoTempFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	path := filepath.Join(dir, "config.json")
	if err := SaveConfig(path, Config{Version: 1, CacheDir: "/tmp/modcache"}); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("config permissions = %o, want 600", info.Mode().Perm())
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("directory entries = %v, want only config.json", entries)
	}
}

func TestSaveMetadataUsesPrivatePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metadata.json")
	if err := SaveMetadata(path, Metadata{Modules: []ModuleRecord{{Module: "github.com/acme/lib", ResolvedVersion: "v1.0.0"}}}); err != nil {
		t.Fatalf("SaveMetadata() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("metadata permissions = %o, want 600", info.Mode().Perm())
	}
}
