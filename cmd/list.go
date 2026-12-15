package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/wkqco33/go-updater/internal/cli"
	"github.com/wkqco33/go-updater/internal/fetcher"
	"github.com/wkqco33/go-updater/internal/guenv"
	"github.com/wkqco33/go-updater/internal/versions"
)

var (
	listJSON        bool
	listCheckLatest bool
)

// fetchLatestStable resolves the newest stable Go release from go.dev. It is a
// package-level seam so tests can exercise --check-latest without network use.
var fetchLatestStable = func(ctx context.Context) (string, error) {
	return fetcher.NewClient(nil).LatestStableVersion(ctx)
}

type listEntry struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type listOutput struct {
	Root     string      `json:"root"`
	Current  string      `json:"current,omitempty"`
	Versions []listEntry `json:"versions"`
	// Latest and LatestInstalled are only populated with --check-latest, so a
	// plain `gu list --json` stays offline and keeps its previous shape.
	Latest          string `json:"latest,omitempty"`
	LatestInstalled *bool  `json:"latest_installed,omitempty"`
}

// listRunner keeps the filesystem and network boundaries injectable instead of
// spreading flag state through the command body.
type listRunner struct {
	resolveRoot func() (string, error)
	fetchLatest func(context.Context) (string, error)
	out         io.Writer
	err         io.Writer
	json        bool
	checkLatest bool
	color       bool
	quiet       bool
}

func newListRunner() listRunner {
	return listRunner{
		resolveRoot: func() (string, error) { return guenv.Resolve(globals.Home) },
		fetchLatest: fetchLatestStable,
		out:         os.Stdout,
		err:         os.Stderr,
	}
}

func (r listRunner) status(format string, args ...any) {
	if r.quiet {
		return
	}
	fmt.Fprintf(r.err, format, args...)
}

func (r listRunner) Run(ctx context.Context) error {
	root, err := r.resolveRoot()
	if err != nil {
		return err
	}
	items, err := versions.NewStore(root).List()
	if err != nil {
		return err
	}

	var latest string
	var latestInstalled bool
	if r.checkLatest {
		r.status("Checking latest Go release...\n")
		latest, err = r.fetchLatest(ctx)
		if err != nil {
			return fmt.Errorf("failed to check latest Go release: %w", err)
		}
		r.status("Latest stable release: %s\n", latest)
		latestInstalled = hasInstalledVersion(items, latest)
	}

	if r.json {
		output := buildListOutput(root, items)
		if latest != "" {
			installed := latestInstalled
			output.Latest = latest
			output.LatestInstalled = &installed
		}
		return json.NewEncoder(r.out).Encode(output)
	}

	if len(items) == 0 {
		fmt.Fprintln(r.out, "설치된 Go 버전이 없습니다. 'gu install' 명령어를 사용하여 설치하세요.")
		writeLatestLine(r.out, latest, latestInstalled)
		return nil
	}

	marker := "*"
	if r.color {
		marker = "\x1b[32m*\x1b[0m"
	}
	fmt.Fprintln(r.out, "설치된 Go 버전 목록:")
	for _, item := range items {
		if item.Active {
			fmt.Fprintf(r.out, "  %s %s (활성화됨)\n", marker, item.Name)
			continue
		}
		fmt.Fprintf(r.out, "    %s\n", item.Name)
	}
	writeLatestLine(r.out, latest, latestInstalled)
	return nil
}

// writeLatestLine prints the --check-latest comparison line and stays silent
// when the comparison was not requested.
func writeLatestLine(w io.Writer, latest string, installed bool) {
	if latest == "" {
		return
	}
	if installed {
		fmt.Fprintf(w, "최신 안정 버전: %s (설치됨)\n", latest)
		return
	}
	fmt.Fprintf(w, "최신 안정 버전: %s (설치 가능: gu install)\n", latest)
}

func hasInstalledVersion(items []versions.Version, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}

var listCmd = &cli.Command{
	Use:   "list",
	Short: "설치된 Go 버전 목록을 출력합니다.",
	Long: `로컬에 설치된 모든 Go 버전과 현재 활성 버전을 출력합니다.
--check-latest를 지정하면 go.dev의 최신 안정 버전과 비교해 업데이트 가능 여부를
함께 보여줍니다.

예시:
  gu list
  gu list --json
  gu list --check-latest
  gu list --json --check-latest

문서: ` + docsURL + `
이슈: ` + issuesURL,
	Args: cli.NoArgs,
	RunE: func(cmd *cli.Command, args []string) error {
		runner := newListRunner()
		runner.out = cmd.OutOrStdout()
		runner.err = cmd.ErrOrStderr()
		runner.json = listJSON
		runner.checkLatest = listCheckLatest
		runner.quiet = globals.Quiet
		runner.color = colorEnabled(cmd.OutOrStdout())
		return runner.Run(cmd.Context())
	},
}

func buildListOutput(root string, items []versions.Version) listOutput {
	output := listOutput{Root: root, Versions: make([]listEntry, 0, len(items))}
	for _, item := range items {
		output.Versions = append(output.Versions, listEntry{Name: item.Name, Active: item.Active})
		if item.Active {
			output.Current = item.Name
		}
	}
	return output
}

func init() {
	listCmd.Flags().BoolVar(&listJSON, "json", "", false, "결과를 JSON으로 출력합니다")
	listCmd.Flags().BoolVar(&listCheckLatest, "check-latest", "", false, "go.dev의 최신 안정 버전과 비교합니다")
	rootCmd.AddCommand(listCmd)
}
