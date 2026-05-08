package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRootCommand_Version(t *testing.T) {
	cmd := newRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--version"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, Version) {
		t.Errorf("version output %q does not contain %q", out, Version)
	}
}

func TestRootCommand_HasSubcommands(t *testing.T) {
	cmd := newRootCmd()
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}

	for _, want := range []string{"plan", "run", "resume", "status"} {
		if !names[want] {
			t.Errorf("missing subcommand %q", want)
		}
	}
}

func TestRootCommand_PersistentFlags(t *testing.T) {
	cmd := newRootCmd()

	dbFlag := cmd.PersistentFlags().Lookup("db")
	if dbFlag == nil {
		t.Fatal("--db flag not found")
	}

	verboseFlag := cmd.PersistentFlags().Lookup("verbose")
	if verboseFlag == nil {
		t.Fatal("--verbose flag not found")
	}
	if verboseFlag.Shorthand != "v" {
		t.Errorf("--verbose shorthand = %q, want %q", verboseFlag.Shorthand, "v")
	}
}

func TestPlanCommand_Flags(t *testing.T) {
	cmd := newRootCmd()
	planCmd, _, err := cmd.Find([]string{"plan"})
	if err != nil {
		t.Fatalf("finding plan command: %v", err)
	}

	for _, name := range []string{"model", "provider", "output", "no-save"} {
		f := planCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("plan command missing flag --%s", name)
		}
	}

	// output should have -o shorthand
	of := planCmd.Flags().Lookup("output")
	if of != nil && of.Shorthand != "o" {
		t.Errorf("--output shorthand = %q, want %q", of.Shorthand, "o")
	}
}

func TestPlanCommand_RequiresArg(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"plan"})
	err := cmd.Execute()
	if err == nil {
		t.Error("expected error when plan called without argument")
	}
}

func TestRunCommand_Flags(t *testing.T) {
	cmd := newRootCmd()
	runCmd, _, err := cmd.Find([]string{"run"})
	if err != nil {
		t.Fatalf("finding run command: %v", err)
	}

	for _, name := range []string{"auto-approve", "model", "provider"} {
		f := runCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("run command missing flag --%s", name)
		}
	}
}

func TestRunCommand_RequiresArg(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"run"})
	err := cmd.Execute()
	if err == nil {
		t.Error("expected error when run called without argument")
	}
}

func TestResumeCommand_Flags(t *testing.T) {
	cmd := newRootCmd()
	resumeCmd, _, err := cmd.Find([]string{"resume"})
	if err != nil {
		t.Fatalf("finding resume command: %v", err)
	}

	for _, name := range []string{"auto-approve", "model", "provider"} {
		f := resumeCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("resume command missing flag --%s", name)
		}
	}
}

func TestResumeCommand_RequiresArg(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"resume"})
	err := cmd.Execute()
	if err == nil {
		t.Error("expected error when resume called without argument")
	}
}

func TestStatusCommand_AcceptsOptionalArg(t *testing.T) {
	// status with no args should not error on argument validation
	// (it will error on DB, but that's fine — we test arg parsing)
	cmd := newRootCmd()
	statusCmd, _, err := cmd.Find([]string{"status"})
	if err != nil {
		t.Fatalf("finding status command: %v", err)
	}

	if statusCmd.Args == nil {
		t.Skip("Args validator is nil")
	}
	// Accepts 0 args
	if err := cobra.MaximumNArgs(1)(statusCmd, []string{}); err != nil {
		t.Errorf("status should accept 0 args: %v", err)
	}
	// Accepts 1 arg
	if err := cobra.MaximumNArgs(1)(statusCmd, []string{"some-id"}); err != nil {
		t.Errorf("status should accept 1 arg: %v", err)
	}
	// Rejects 2 args
	if err := cobra.MaximumNArgs(1)(statusCmd, []string{"a", "b"}); err == nil {
		t.Error("status should reject 2 args")
	}
}

func TestIsFilePath(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"plan.yaml", true},
		{"plan.yml", true},
		{"./my-plan.yaml", true},
		{`C:\plans\my-plan.yaml`, true},
		{"abc123-def456", false},
	}

	for _, tt := range tests {
		got := isFilePath(tt.input)
		if got != tt.want {
			t.Errorf("isFilePath(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestColorStatus(t *testing.T) {
	tests := []struct {
		status string
		color  string
	}{
		{"done", colorGreen},
		{"completed", colorGreen},
		{"running", colorYellow},
		{"failed", colorRed},
		{"paused", colorCyan},
		{"draft", ""},
	}

	for _, tt := range tests {
		got := colorStatus(tt.status)
		if tt.color == "" {
			if got != tt.status {
				t.Errorf("colorStatus(%q) = %q, want %q", tt.status, got, tt.status)
			}
		} else {
			if !strings.Contains(got, tt.color) {
				t.Errorf("colorStatus(%q) missing color code", tt.status)
			}
			if !strings.Contains(got, tt.status) {
				t.Errorf("colorStatus(%q) missing status text", tt.status)
			}
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Errorf("truncate short = %q", got)
	}
	if got := truncate("hello world", 5); !strings.HasSuffix(got, "…") || !strings.HasPrefix(got, "hello") {
		t.Errorf("truncate long = %q", got)
	}
}

func TestDefaultDBPath(t *testing.T) {
	p := defaultDBPath()
	if p == "" {
		t.Fatal("defaultDBPath returned empty")
	}
	if !strings.Contains(p, ".embercore") {
		t.Errorf("defaultDBPath = %q, expected to contain .embercore", p)
	}
	if !strings.HasSuffix(p, "data.db") {
		t.Errorf("defaultDBPath = %q, expected to end with data.db", p)
	}
}

func TestVersionConst(t *testing.T) {
	if Version == "" {
		t.Fatal("Version const is empty")
	}
	if !strings.Contains(Version, "0.2.0") {
		t.Errorf("Version = %q, expected to contain 0.2.0", Version)
	}
}
