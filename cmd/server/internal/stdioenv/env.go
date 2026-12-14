// Package stdioenv disables Cortex's eager file output for inherited stdio mode.
// Cortex v1.0.5 initializes its default logger before main runs.
package stdioenv

import "os"

func init() {
	if os.Getenv("TRANSPORT_MODE") == "stdio" {
		_ = os.Setenv("MCP_DISABLE_LOGGING", "true")
	}
}
