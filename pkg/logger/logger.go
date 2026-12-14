// Package logger provides logging utilities for the public API of the db-mcp-server.
package logger

import (
	"fmt"
	"os"
	"strings"
	"time"

	intLogger "github.com/FreePeak/db-mcp-server/internal/logger"
)

var (
	initialized bool
	level       string
	logFile     *intLogger.FileWriter
)

// Initialize sets the minimum log level and uses the default stdio log directory.
func Initialize(logLevel string) {
	InitializeWithLogDir(logLevel, "")
}

// InitializeWithLogDir overrides the stdio log directory when dir is nonempty.
func InitializeWithLogDir(logLevel, dir string) {
	level = logLevel
	if logFile != nil {
		_ = logFile.Close()
		logFile = nil
	}
	if os.Getenv("TRANSPORT_MODE") == "stdio" {
		logFile = intLogger.NewFileWriter(dir, time.Now().Format("pkg-logger-20060102-150405.log"))
	}
	initialized = true
}

// ensureInitialized makes sure the logger is initialized
func ensureInitialized() {
	if !initialized {
		// Default to info level
		Initialize("info")
	}
}

// Debug logs a debug message
func Debug(format string, v ...interface{}) {
	ensureInitialized()
	if !shouldLog("debug") {
		return
	}
	logMessage("DEBUG", format, v...)
}

// Info logs an info message
func Info(format string, v ...interface{}) {
	ensureInitialized()
	if !shouldLog("info") {
		return
	}
	logMessage("INFO", format, v...)
}

// Warn logs a warning message
func Warn(format string, v ...interface{}) {
	ensureInitialized()
	if !shouldLog("warn") {
		return
	}
	logMessage("WARN", format, v...)
}

// Error logs an error message
func Error(format string, v ...interface{}) {
	ensureInitialized()
	if !shouldLog("error") {
		return
	}
	logMessage("ERROR", format, v...)
}

// shouldLog determines if we should log a message based on the level
func shouldLog(msgLevel string) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
	}

	currentLevel := levels[strings.ToLower(level)]
	messageLevel := levels[strings.ToLower(msgLevel)]

	return messageLevel >= currentLevel
}

// logMessage sends a log message to the appropriate destination
func logMessage(level string, format string, v ...interface{}) {
	if logFile != nil {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		if _, err := fmt.Fprintf(logFile, "[%s] %s: %s\n", timestamp, level, fmt.Sprintf(format, v...)); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write to log file: %v\n", err)
		}
		return
	}

	switch strings.ToUpper(level) {
	case "DEBUG":
		intLogger.Debug(format, v...)
	case "INFO":
		intLogger.Info(format, v...)
	case "WARN":
		intLogger.Warn(format, v...)
	case "ERROR":
		intLogger.Error(format, v...)
	}
}
