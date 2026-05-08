// Package main is the entry point for the embercore CLI.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
)

const Version = "0.2.0-dev"

//go:generate echo "embercore version: 0.2.0-dev"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	cmd := newRootCmd()
	if err := cmd.ExecuteContext(ctx); err != nil {
		// Cobra already prints the error; just exit with code 1.
		os.Exit(1)
	}
}

// initLogger creates an slog.Logger at the appropriate level.
func initLogger(verbose bool) *slog.Logger {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

// defaultDBPath returns ~/.embercore/data.db, creating the directory if needed.
func defaultDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "data.db"
	}
	dir := home + string(os.PathSeparator) + ".embercore"
	_ = os.MkdirAll(dir, 0o755)
	return dir + string(os.PathSeparator) + "data.db"
}

// ANSI color helpers
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

func colorStatus(status string) string {
	switch status {
	case "done", "completed":
		return colorGreen + status + colorReset
	case "running", "in_progress":
		return colorYellow + status + colorReset
	case "failed":
		return colorRed + status + colorReset
	case "paused":
		return colorCyan + status + colorReset
	default:
		return status
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, colorRed+"Error: "+format+colorReset+"\n", args...)
}
