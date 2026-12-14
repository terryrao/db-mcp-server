package logger

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStdioLogDir(t *testing.T) {
	t.Setenv("TRANSPORT_MODE", "stdio")
	dir := filepath.Join(t.TempDir(), "explicit")
	InitializeWithLogDir("warn", dir)
	Info("filtered")
	require.NoDirExists(t, dir)
	Warn("check %d", 42)
	files, err := filepath.Glob(filepath.Join(dir, "pkg-logger-*.log"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	data, err := os.ReadFile(files[0])
	require.NoError(t, err)
	require.Contains(t, string(data), "check 42")
	require.NotContains(t, string(data), "filtered")
}
