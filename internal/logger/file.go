package logger

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// FileWriter creates the directory and log file on the first nonempty write.
type FileWriter struct {
	mu   sync.Mutex
	path string
	file *os.File
}

// NewFileWriter resolves an empty dir from the current working directory.
func NewFileWriter(dir, name string) *FileWriter {
	dir, err := logDirectory(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to determine log directory: %v\n", err)
		return &FileWriter{}
	}
	return &FileWriter{path: filepath.Join(dir, name)}
}

func logDirectory(dir string) (string, error) {
	if dir != "" {
		return filepath.Abs(dir)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	name := filepath.Base(cwd)
	if name == string(filepath.Separator) {
		name = "root"
	}
	sum := sha256.Sum256([]byte(cwd))
	project := fmt.Sprintf("%s-%x", name, sum[:6])
	return filepath.Join(home, ".db-mcp-server", "logs", project), nil
}

func (w *FileWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.path == "" {
		return os.Stderr.Write(p)
	}
	if w.file == nil {
		err := os.MkdirAll(filepath.Dir(w.path), 0700)
		if err == nil {
			w.file, err = os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create log file: %v\n", err)
			w.path = ""
			return os.Stderr.Write(p)
		}
	}
	return w.file.Write(p)
}

func (w *FileWriter) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	return w.file.Sync()
}

func (w *FileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	return w.file.Close()
}
