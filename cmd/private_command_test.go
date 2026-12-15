package cmd

import (
	"strings"
	"testing"
)

// A command that only groups subcommands must never succeed silently: no
// arguments shows its help, an unknown subcommand is a usage error.
func TestPrivateContainerShowsHelpWithoutSubcommand(t *testing.T) {
	out, errOut, err := runRootCommand(t, "private")
	if err != nil {
		t.Fatalf("gu private error = %v", err)
	}
	for _, want := range []string{"config", "sync", "clean"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q: %q", want, out)
		}
	}
	if errOut != "" {
		t.Fatalf("stderr = %q, want empty", errOut)
	}
}

func TestPrivateContainerRejectsUnknownSubcommand(t *testing.T) {
	out, errOut, err := runRootCommand(t, "private", "bogus")
	if err == nil {
		t.Fatal("gu private bogus error = nil, want usage error")
	}
	if got := ExitCode(err); got != 2 {
		t.Fatalf("ExitCode() = %d, want 2 (%v)", got, err)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if !strings.Contains(errOut+err.Error(), "bogus") {
		t.Fatalf("error %q / stderr %q do not name the unknown subcommand", err, errOut)
	}
}

func TestPrivateConfigContainerShowsHelpWithoutSubcommand(t *testing.T) {
	out, _, err := runRootCommand(t, "private", "config")
	if err != nil {
		t.Fatalf("gu private config error = %v", err)
	}
	for _, want := range []string{"init", "set", "show"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q: %q", want, out)
		}
	}
}

func TestPrivateConfigContainerRejectsUnknownSubcommand(t *testing.T) {
	_, _, err := runRootCommand(t, "private", "config", "bogus")
	if err == nil {
		t.Fatal("gu private config bogus error = nil, want usage error")
	}
	if got := ExitCode(err); got != 2 {
		t.Fatalf("ExitCode() = %d, want 2 (%v)", got, err)
	}
}

func TestEnvContainerShowsHelpWithoutSubcommand(t *testing.T) {
	out, _, err := runRootCommand(t, "env")
	if err != nil {
		t.Fatalf("gu env error = %v", err)
	}
	for _, want := range []string{"init", "show", "set", "unset"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q: %q", want, out)
		}
	}
}
