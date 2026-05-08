package state

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSanitizeFilename(t *testing.T) {
	t.Run("valid filename", func(t *testing.T) {
		got, err := sanitizeFilename("output.json")
		require.NoError(t, err)
		assert.Equal(t, "output.json", got)
	})

	t.Run("rejects path traversal with dots", func(t *testing.T) {
		_, err := sanitizeFilename("../../etc/passwd")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "path traversal")
	})

	t.Run("rejects absolute path", func(t *testing.T) {
		// Use a Unix-style absolute path so the test works on all platforms.
		_, err := sanitizeFilename("/etc/passwd")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "absolute")
	})

	t.Run("rejects embedded dotdot", func(t *testing.T) {
		_, err := sanitizeFilename("foo/../bar")
		// filepath.Clean("foo/../bar") = "bar" which is valid,
		// but "subdir/../../etc" should be caught.
		require.NoError(t, err) // foo/../bar cleans to "bar" — that's fine

		_, err = sanitizeFilename("subdir/../../etc")
		require.Error(t, err)
	})

	t.Run("cleans simple path", func(t *testing.T) {
		got, err := sanitizeFilename("./output.json")
		require.NoError(t, err)
		assert.Equal(t, "output.json", got)
	})
}

func TestWriteOutput_PathTraversal(t *testing.T) {
	err := WriteOutput("../../etc/evil", "payload")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path traversal")
}

func TestReadOutput_PathTraversal(t *testing.T) {
	_, err := ReadOutput("../../etc/passwd")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path traversal")
}

func TestAcquireLock_Atomic(t *testing.T) {
	// Use a unique filename for this test to avoid conflicts.
	filename := "test-lock-atomic-" + t.Name()
	defer ReleaseLock(filename)

	err := AcquireLock(filename)
	require.NoError(t, err)

	// Verify the lockfile exists and contains our PID.
	lp, err := lockPath(filename)
	require.NoError(t, err)
	data, err := os.ReadFile(lp)
	require.NoError(t, err)
	assert.Contains(t, string(data), fmt.Sprintf("%d", os.Getpid()))

	ReleaseLock(filename)

	// After release, acquire should succeed again.
	err = AcquireLock(filename)
	require.NoError(t, err)
	ReleaseLock(filename)
}

func TestAcquireLock_PathTraversal(t *testing.T) {
	err := AcquireLock("../../etc/evil")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path traversal")
}

func TestAcquireLock_StaleLockCleared(t *testing.T) {
	filename := "test-stale-lock"
	defer ReleaseLock(filename)

	// Manually create a lock with a dead PID (PID 99999999 very unlikely alive).
	lp, err := lockPath(filename)
	require.NoError(t, err)

	dir := filepath.Dir(lp)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(lp, []byte("99999999"), 0o644))

	// AcquireLock should clear the stale lock and succeed.
	err = AcquireLock(filename)
	require.NoError(t, err)

	ReleaseLock(filename)
}
