// Package state manages all file I/O for the pipeline.
//
// Design decisions:
//   - Atomic writes: write to .tmp then rename(). rename() is atomic on POSIX
//     and NTFS. A crash mid-write leaves the original file intact.
//   - PID lockfile: prevents concurrent tool calls from corrupting shared state.
//     Stale locks (dead process) are auto-cleared.
//   - Session meta: tracks completed stages so run_workflow can resume after a crash.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/embercore-labs/embercore/packages/engine/internal/logger"
)

// StageKey identifies a pipeline stage.
type StageKey string

const (
	StagePMPlan    StageKey = "pm_plan"
	StageResearch  StageKey = "research"
	StageBrand     StageKey = "brand"
	StageUX        StageKey = "ux"
	StageGTM       StageKey = "gtm"
	StageAssembled StageKey = "assembled"
)

// SessionMeta is persisted to .session.meta.json.
type SessionMeta struct {
	StartedAt       string            `json:"startedAt"`
	BriefPath       string            `json:"briefPath"`
	CompletedStages []StageKey        `json:"completedStages"`
	IterationCounts map[StageKey]int  `json:"iterationCounts"`
	HumanNotes      map[string]string `json:"humanNotes"`
}

const metaFile = ".session.meta.json"

func OutputDir() (string, error) {
	dir := filepath.Join(cwd(), "output")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}
	return dir, nil
}

func cwd() string {
	d, err := os.Getwd()
	if err != nil {
		return "."
	}
	return d
}

// sanitizeFilename validates that filename does not escape the output directory.
func sanitizeFilename(filename string) (string, error) {
	cleaned := filepath.Clean(filename)
	// Check for absolute paths (both Unix / and Windows C:\ style)
	if filepath.IsAbs(cleaned) || (len(cleaned) >= 1 && cleaned[0] == '/') || (len(cleaned) >= 2 && cleaned[1] == ':') {
		return "", fmt.Errorf("absolute paths are not allowed: %q", filename)
	}
	if strings.HasPrefix(cleaned, "..") || strings.Contains(cleaned, string(filepath.Separator)+"..") {
		return "", fmt.Errorf("path traversal is not allowed: %q", filename)
	}
	return cleaned, nil
}

// WriteOutput writes content to output/filename atomically.
func WriteOutput(filename, content string) error {
	safe, err := sanitizeFilename(filename)
	if err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	dir, err := OutputDir()
	if err != nil {
		return err
	}
	finalPath := filepath.Join(dir, safe)
	tmpPath := finalPath + ".tmp"

	if err := os.WriteFile(tmpPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write tmp %s: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("rename %s → %s: %w", tmpPath, finalPath, err)
	}

	logger.Info("written", "file", finalPath)
	return nil
}

// ReadOutput reads output/filename. Returns a descriptive error if not found.
func ReadOutput(filename string) (string, error) {
	safe, err := sanitizeFilename(filename)
	if err != nil {
		return "", fmt.Errorf("read output: %w", err)
	}
	dir, err := OutputDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, safe)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("stage output %q not found — run the prior stage first", filename)
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", p, err)
	}
	return string(b), nil
}

// ReadBrief reads the product brief from briefPath, defaulting to ./product_brief.md.
func ReadBrief(briefPath string) (string, error) {
	if briefPath == "" {
		briefPath = filepath.Join(cwd(), "product_brief.md")
	}
	b, err := os.ReadFile(briefPath)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("product_brief.md not found at %s — create this file in your project root", briefPath)
	}
	if err != nil {
		return "", fmt.Errorf("read brief: %w", err)
	}
	return string(b), nil
}

func OutputExists(filename string) bool {
	safe, err := sanitizeFilename(filename)
	if err != nil {
		return false
	}
	dir, err := OutputDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, safe))
	return err == nil
}

func lockPath(filename string) (string, error) {
	safe, err := sanitizeFilename(filename)
	if err != nil {
		return "", fmt.Errorf("lock path: %w", err)
	}
	dir, err := OutputDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, safe+".lock"), nil
}

// AcquireLock creates a PID lockfile atomically using O_CREATE|O_EXCL.
// Stale locks from dead processes are auto-cleared.
func AcquireLock(filename string) error {
	lp, err := lockPath(filename)
	if err != nil {
		return err
	}

	// Try atomic create first — O_CREATE|O_EXCL fails if the file exists.
	f, err := os.OpenFile(lp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		// Lock file didn't exist — we own it.
		_, wErr := f.WriteString(strconv.Itoa(os.Getpid()))
		f.Close()
		if wErr != nil {
			os.Remove(lp)
			return fmt.Errorf("write lock: %w", wErr)
		}
		return nil
	}

	// File already exists — check if the owning process is still alive.
	b, readErr := os.ReadFile(lp)
	if readErr != nil {
		return fmt.Errorf("%s is locked (cannot read lock): %w", filename, readErr)
	}
	pid, convErr := strconv.Atoi(strings.TrimSpace(string(b)))
	if convErr == nil {
		proc, findErr := os.FindProcess(pid)
		if findErr == nil {
			if sigErr := proc.Signal(os.Signal(nil)); sigErr == nil {
				return fmt.Errorf("%s is locked by process %d — retry in a moment", filename, pid)
			}
		}
	}

	// Stale lock — remove and retry once.
	logger.Warn("clearing stale lock", "file", filename, "pid", pid)
	os.Remove(lp)

	f, err = os.OpenFile(lp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("%s lock contention: %w", filename, err)
	}
	_, wErr := f.WriteString(strconv.Itoa(os.Getpid()))
	f.Close()
	if wErr != nil {
		os.Remove(lp)
		return fmt.Errorf("write lock: %w", wErr)
	}
	return nil
}

// ReleaseLock removes the lockfile. Always call via defer.
func ReleaseLock(filename string) {
	if lp, err := lockPath(filename); err == nil {
		os.Remove(lp)
	}
}

func InitSession(briefPath string) error {
	meta := SessionMeta{
		StartedAt:       nowISO(),
		BriefPath:       briefPath,
		CompletedStages: []StageKey{},
		IterationCounts: map[StageKey]int{},
		HumanNotes:      map[string]string{},
	}
	return writeJSON(metaFile, meta)
}

func LoadSession() (*SessionMeta, error) {
	raw, err := ReadOutput(metaFile)
	if err != nil {
		return nil, err
	}
	var meta SessionMeta
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		return nil, fmt.Errorf("session meta is corrupted — delete ./output/.session.meta.json and restart")
	}
	if meta.IterationCounts == nil {
		meta.IterationCounts = map[StageKey]int{}
	}
	if meta.HumanNotes == nil {
		meta.HumanNotes = map[string]string{}
	}
	return &meta, nil
}

func MarkStageComplete(stage StageKey) {
	meta, err := LoadSession()
	if err != nil {
		return
	}
	for _, s := range meta.CompletedStages {
		if s == stage {
			return
		}
	}
	meta.CompletedStages = append(meta.CompletedStages, stage)
	writeJSON(metaFile, meta) //nolint:errcheck
}

func IsStageComplete(stage StageKey) bool {
	meta, err := LoadSession()
	if err != nil {
		return false
	}
	for _, s := range meta.CompletedStages {
		if s == stage {
			return true
		}
	}
	return false
}

func IncrementIteration(stage StageKey) int {
	meta, err := LoadSession()
	if err != nil {
		return 0
	}
	meta.IterationCounts[stage]++
	n := meta.IterationCounts[stage]
	writeJSON(metaFile, meta) //nolint:errcheck
	return n
}

func SaveHumanNote(checkpoint, notes string) {
	meta, err := LoadSession()
	if err != nil {
		return
	}
	meta.HumanNotes[checkpoint] = notes
	writeJSON(metaFile, meta) //nolint:errcheck
}

func writeJSON(filename string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	return WriteOutput(filename, string(b))
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}
