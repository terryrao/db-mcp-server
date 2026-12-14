package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStdioStartup(t *testing.T) {
	if os.Getenv("DB_MCP_TEST_STDIO") == "1" {
		os.Args = []string{os.Args[0], "-log-level", "error"}
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
		main()
		return
	}

	exe, err := os.Executable()
	require.NoError(t, err)
	dir := t.TempDir()
	config := `{"connections":[{"id":"local","type":"sqlite","database_path":":memory:","use_modernc_driver":true}]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.json"), []byte(config), 0600))
	run := func(verbose string) {
		t.Helper()
		cmd := exec.Command(exe, "-test.run=^TestStdioStartup$")
		cmd.Dir = dir
		cmd.Env = []string{
			"DB_MCP_TEST_STDIO=1", "HOME=" + dir, "USERPROFILE=" + dir,
			"TRANSPORT_MODE=stdio", "VERBOSE=" + verbose,
		}
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		require.NoDirExists(t, filepath.Join(dir, "logs"))
	}

	logs := filepath.Join(dir, ".db-mcp-server", "logs")
	run("false")
	require.NoDirExists(t, logs)
	run("true")
	files, err := filepath.Glob(filepath.Join(logs, "*", "*.log"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		content, err := os.ReadFile(file)
		require.NoError(t, err)
		require.NotEmpty(t, content)
	}
}
