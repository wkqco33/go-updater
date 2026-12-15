package cmd

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/wkqco33/go-updater/internal/cli"
)

// buildVersion is overridden by release builds with -ldflags. Local builds
// report dev. It is declared before rootCmd so --version is populated at startup.
var buildVersion = "dev"

const (
	docsURL   = "https://github.com/wkqco33/go-updater#readme"
	issuesURL = "https://github.com/wkqco33/go-updater/issues"
)

// NewRoot builds the command tree with the shared global flags attached.
func NewRoot() *cli.Command {
	root := &cli.Command{
		Use:     "gu",
		Short:   "Go 언어를 설치하거나 최신 버전으로 업데이트하는 도구입니다.",
		Version: buildVersion,
		Long: `go.dev 릴리스 정보를 바탕으로 Go를 설치하고, 여러 버전을 전환·정리하는 CLI입니다.

예시:
  gu install             최신 안정 버전 설치
  gu install 1.20        1.20.x 최신 패치 설치
  gu use 1.20            설치된 1.20.x로 전환
  gu list                설치된 버전 확인
  gu list --json         기계 판독용 JSON 출력 (/version, env show도 지원)
  gu list --check-latest 최신 안정 버전과 비교
  gu clean --unused      사용하지 않는 버전 정리

환경변수:
  GU_HOME   gu가 버전과 캐시를 관리할 루트 (기본값: ~/.go)
  NO_COLOR  색상 출력 끄기
  TERM=dumb 색상 출력 끄기

문서: ` + docsURL + `
이슈: ` + issuesURL,
		Args: cli.NoArgs,
		PersistentPreRun: func(cmd *cli.Command, args []string) {
			level := slog.LevelInfo
			if globals.Debug {
				level = slog.LevelDebug
			}
			slog.SetDefault(slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), &slog.HandlerOptions{Level: level})))
		},
		RunE: func(cmd *cli.Command, args []string) error {
			cmd.Help()
			return nil
		},
	}
	registerGlobalFlags(root)
	return root
}

var rootCmd = NewRoot()

// Execute runs the root command for the process, without a signal-aware
// context. Prefer ExecuteContext from main.
func Execute() error { return rootCmd.Execute() }

// ExecuteContext runs the root command with a context that is canceled when
// the process receives SIGINT/SIGTERM, so in-flight work can clean up before
// the command returns context.Canceled.
func ExecuteContext(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx, os.Args[1:])
}

// ExitCode maps an Execute error to the documented process exit code.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, context.Canceled) {
		return 130
	}
	return cli.ExitCode(err)
}

// RuntimeHint returns the follow-up hint for runtime failures (exit code 1).
// Usage errors and --quiet runs print nothing extra.
func RuntimeHint(err error) string {
	if err == nil || ExitCode(err) != 1 || globals.Quiet {
		return ""
	}
	return "문제가 계속되면 이슈를 남겨주세요: " + issuesURL
}
