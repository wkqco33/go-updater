package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/wkqco33/go-updater/internal/cli"
	"github.com/wkqco33/go-updater/internal/installer"
)

func TestExitCodeMapsCanceledContextTo130(t *testing.T) {
	if got := ExitCode(fmt.Errorf("install canceled: %w", context.Canceled)); got != 130 {
		t.Fatalf("ExitCode(canceled) = %d, want 130", got)
	}
	if got := ExitCode(nil); got != 0 {
		t.Fatalf("ExitCode(nil) = %d, want 0", got)
	}
}

func TestRuntimeHintPointsAtIssueTrackerForRuntimeFailures(t *testing.T) {
	withGlobals(t, GlobalOptions{})

	if hint := RuntimeHint(errors.New("boom")); !strings.Contains(hint, issuesURL) {
		t.Fatalf("RuntimeHint() = %q, want the issue URL", hint)
	}
	if hint := RuntimeHint(nil); hint != "" {
		t.Fatalf("RuntimeHint(nil) = %q, want empty", hint)
	}
	usageErr := cli.NewUsageError(errors.New("bad usage"))
	if hint := RuntimeHint(usageErr); hint != "" {
		t.Fatalf("RuntimeHint(usage error) = %q, want empty", hint)
	}

	withGlobals(t, GlobalOptions{Quiet: true})
	if hint := RuntimeHint(errors.New("boom")); hint != "" {
		t.Fatalf("RuntimeHint() with --quiet = %q, want empty", hint)
	}
}

func TestColorEnabledHonorsTermDumb(t *testing.T) {
	previous := terminalWriter
	terminalWriter = func(io.Writer) bool { return true }
	t.Cleanup(func() { terminalWriter = previous })
	withGlobals(t, GlobalOptions{})
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")

	if !colorEnabled(&strings.Builder{}) {
		t.Fatal("colorEnabled() = false on a TTY with TERM=xterm-256color")
	}

	t.Setenv("TERM", "dumb")
	if colorEnabled(&strings.Builder{}) {
		t.Fatal("colorEnabled() = true with TERM=dumb")
	}
	if progressEnabled(&strings.Builder{}) {
		t.Fatal("progressEnabled() = true with TERM=dumb")
	}
}

func TestInstallRunnerAbortsWhenContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	installCalled := false
	runner := installRunner{
		fetchDownloadURL: stubRelease,
		installGo: func(context.Context, string, string, string, string, installer.Options) error {
			installCalled = true
			return nil
		},
		resolveRoot: func() (string, error) { return t.TempDir(), nil },
		out:         &bytes.Buffer{},
		err:         &bytes.Buffer{},
	}

	err := runner.Run(ctx, nil, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
	if installCalled {
		t.Fatal("installGo was called after cancellation")
	}
}

func TestHelpOutputIsLocalizedAndDocumentsJsonAndEnv(t *testing.T) {
	out, _, err := runRootCommand(t, "--help")
	if err != nil {
		t.Fatalf("--help error = %v", err)
	}
	for _, want := range []string{
		"사용법:",
		"명령어:",
		"도움말 출력",
		"--json",
		"--check-latest",
		"GU_HOME",
		`"gu [command] --help"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q:\n%s", want, out)
		}
	}
	for _, banned := range []string{"print help", "print version", "Usage:", "Available Commands:", "Global Flags:"} {
		if strings.Contains(out, banned) {
			t.Fatalf("help output still contains English label %q:\n%s", banned, out)
		}
	}
}

func TestSubcommandHelpLocalizesGlobalFlags(t *testing.T) {
	out, _, err := runRootCommand(t, "install", "--help")
	if err != nil {
		t.Fatalf("install --help error = %v", err)
	}
	for _, want := range []string{"전역 플래그:", "플래그:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q:\n%s", want, out)
		}
	}
}

func TestFlagDefaultsAppearInHelp(t *testing.T) {
	out, _, err := runRootCommand(t, "private", "sync", "--help")
	if err != nil {
		t.Fatalf("private sync --help error = %v", err)
	}
	for _, want := range []string{"(기본값: 3)", "(기본값: true)", "기본값: manual"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q:\n%s", want, out)
		}
	}
}

func TestInstallHelpExplainsDirScope(t *testing.T) {
	out, _, err := runRootCommand(t, "install", "--help")
	if err != nil {
		t.Fatalf("install --help error = %v", err)
	}
	if !strings.Contains(out, "이번 설치에만 적용할 설치 루트") {
		t.Fatalf("install help does not scope --dir to this install:\n%s", out)
	}
}

func TestArgumentErrorsAreKoreanUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing arg", []string{"use"}, "인자 1개가 필요합니다"},
		{"too many args", []string{"clean", "1.20", "1.21"}, "인자를 최대 1개까지 받습니다"},
		{"positional arg on leaf", []string{"list", "extra"}, `알 수 없는 명령입니다: "extra"`},
		{"unknown flag", []string{"--nope"}, "알 수 없는 플래그입니다: --nope"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := runRootCommand(t, tt.args...)
			if err == nil {
				t.Fatalf("%v error = nil, want usage error", tt.args)
			}
			if got := ExitCode(err); got != 2 {
				t.Fatalf("ExitCode() = %d, want 2 (%v)", got, err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want %q", err, tt.want)
			}
		})
	}
}

func TestUseCommandReportsMissingVersionInKoreanWithOriginalInput(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0"}, "")
	withGlobals(t, GlobalOptions{Home: root})

	_, _, err := runRootCommand(t, "use", "9.9.9", "--home", root)
	if err == nil {
		t.Fatal("gu use 9.9.9 error = nil, want missing version error")
	}
	if got := ExitCode(err); got != 1 {
		t.Fatalf("ExitCode() = %d, want 1 (%v)", got, err)
	}
	for _, want := range []string{"9.9.9", "설치되어 있지 않습니다", "gu list"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %q, want %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "go9.9.9") {
		t.Fatalf("error normalized the user input: %q", err)
	}
}

func TestCleanActiveVersionErrorIsKorean(t *testing.T) {
	root := seedInstalledVersions(t, []string{"go1.23.0"}, "go1.23.0")
	withGlobals(t, GlobalOptions{Home: root})

	_, errOut, err := runCopiedCommand(t, cleanCmd, "", []string{"go1.23.0"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut, "사용 중") || !strings.Contains(errOut, "use") {
		t.Fatalf("stderr = %q, want Korean message with a next command", errOut)
	}
}
