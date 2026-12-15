package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withFetchLatestStable replaces the go.dev network seam so no test reaches
// the network, and restores it on cleanup.
func withFetchLatestStable(t *testing.T, fetch func(context.Context) (string, error)) {
	t.Helper()
	previous := fetchLatestStable
	fetchLatestStable = fetch
	t.Cleanup(func() { fetchLatestStable = previous })
}

// seedInstalledVersions creates the given versions under a temporary gu root
// and optionally links the last one as current.
func seedInstalledVersions(t *testing.T, names []string, active string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range names {
		if err := os.MkdirAll(filepath.Join(root, "versions", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if active != "" {
		if err := os.Symlink(filepath.Join(root, "versions", active), filepath.Join(root, "current")); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestListHelpDocumentsCheckLatestFlag(t *testing.T) {
	out, _, err := runRootCommand(t, "list", "--help")
	if err != nil {
		t.Fatalf("list --help error = %v", err)
	}
	if !strings.Contains(out, "--check-latest") {
		t.Fatalf("help output missing --check-latest:\n%s", out)
	}
}

func TestListCheckLatestReportsAvailableUpdate(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0", "go1.22.5"}, "go1.23.0")
	withFetchLatestStable(t, func(context.Context) (string, error) { return "go1.24.0", nil })

	out, _, err := runRootCommand(t, "list", "--home", root, "--check-latest")
	if err != nil {
		t.Fatalf("list --check-latest error = %v", err)
	}
	if !strings.Contains(out, "최신 안정 버전: go1.24.0 (설치 가능: gu install)") {
		t.Fatalf("output = %q", out)
	}
	if strings.Contains(out, "(설치됨)") {
		t.Fatalf("output reported latest as installed: %q", out)
	}
}

func TestListCheckLatestReportsInstalledLatest(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.24.0", "go1.23.0"}, "go1.24.0")
	withFetchLatestStable(t, func(context.Context) (string, error) { return "go1.24.0", nil })

	out, _, err := runRootCommand(t, "list", "--home", root, "--check-latest")
	if err != nil {
		t.Fatalf("list --check-latest error = %v", err)
	}
	if !strings.Contains(out, "최신 안정 버전: go1.24.0 (설치됨)") {
		t.Fatalf("output = %q", out)
	}
	if strings.Contains(out, "설치 가능") {
		t.Fatalf("output offered installation of an installed version: %q", out)
	}
}

func TestListCheckLatestJSONReportsLatestFields(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0"}, "go1.23.0")
	withFetchLatestStable(t, func(context.Context) (string, error) { return "go1.24.0", nil })

	out, _, err := runRootCommand(t, "list", "--home", root, "--json", "--check-latest")
	if err != nil {
		t.Fatalf("list --json --check-latest error = %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("output is not JSON (%v): %q", err, out)
	}
	if parsed["latest"] != "go1.24.0" {
		t.Fatalf("latest = %v, want go1.24.0", parsed["latest"])
	}
	installed, ok := parsed["latest_installed"]
	if !ok {
		t.Fatalf("latest_installed missing from %q", out)
	}
	if installed != false {
		t.Fatalf("latest_installed = %v, want false", installed)
	}
}

func TestListCheckLatestJSONReportsInstalledLatest(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.24.0"}, "go1.24.0")
	withFetchLatestStable(t, func(context.Context) (string, error) { return "go1.24.0", nil })

	out, _, err := runRootCommand(t, "list", "--home", root, "--json", "--check-latest")
	if err != nil {
		t.Fatalf("list --json --check-latest error = %v", err)
	}
	var parsed listOutput
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("output is not JSON (%v): %q", err, out)
	}
	if parsed.Latest != "go1.24.0" {
		t.Fatalf("Latest = %q, want go1.24.0", parsed.Latest)
	}
	if parsed.LatestInstalled == nil || !*parsed.LatestInstalled {
		t.Fatalf("LatestInstalled = %v, want true", parsed.LatestInstalled)
	}
}

func TestListWithoutCheckLatestDoesNotFetch(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0"}, "go1.23.0")
	withFetchLatestStable(t, func(context.Context) (string, error) {
		t.Error("fetchLatestStable called without --check-latest")
		return "", errors.New("unexpected network access")
	})

	out, _, err := runRootCommand(t, "list", "--home", root)
	if err != nil {
		t.Fatalf("list error = %v", err)
	}
	if !strings.Contains(out, "go1.23.0") {
		t.Fatalf("output = %q", out)
	}
	if strings.Contains(out, "최신 안정 버전") {
		t.Fatalf("output mentioned latest without the flag: %q", out)
	}
}

func TestListCheckLatestPropagatesFetchFailure(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0"}, "go1.23.0")
	withFetchLatestStable(t, func(context.Context) (string, error) {
		return "", errors.New("go.dev unreachable")
	})

	out, _, err := runRootCommand(t, "list", "--home", root, "--check-latest")
	if err == nil {
		t.Fatal("list --check-latest error = nil, want fetch failure")
	}
	if !strings.Contains(err.Error(), "go.dev unreachable") {
		t.Fatalf("error = %v, want wrapped fetch cause", err)
	}
	if got := ExitCode(err); got != 1 {
		t.Fatalf("ExitCode() = %d, want 1 (%v)", got, err)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty on fetch failure", out)
	}
}

func TestListCheckLatestOnEmptyStoreReportsLatest(t *testing.T) {
	root := t.TempDir()
	withFetchLatestStable(t, func(context.Context) (string, error) { return "go1.24.0", nil })

	out, _, err := runRootCommand(t, "list", "--home", root, "--check-latest")
	if err != nil {
		t.Fatalf("list --check-latest error = %v", err)
	}
	if !strings.Contains(out, "설치된 Go 버전이 없습니다") {
		t.Fatalf("output = %q", out)
	}
	if !strings.Contains(out, "최신 안정 버전: go1.24.0 (설치 가능: gu install)") {
		t.Fatalf("output = %q", out)
	}
}

func TestListCheckLatestKeepsStatusMessagesOffStdout(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0"}, "go1.23.0")
	withFetchLatestStable(t, func(context.Context) (string, error) { return "go1.24.0", nil })

	out, errOut, err := runRootCommand(t, "list", "--home", root, "--check-latest")
	if err != nil {
		t.Fatalf("list --check-latest error = %v", err)
	}
	if strings.Contains(out, "Fetching") {
		t.Fatalf("progress leaked into stdout: %q", out)
	}
	if !strings.Contains(errOut, "go1.24.0") {
		t.Fatalf("stderr = %q, want progress mentioning the fetched version", errOut)
	}
}
