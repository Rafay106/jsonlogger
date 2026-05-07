package jsonlogger

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewCreatesLogFile(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Level:         "debug",
		Dir:           dir,
		Project:       "test-project",
		AppID:         "test-app",
		ServerID:      "test-server",
		RetentionDays: 1,
	}

	log, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer log.Close()

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 log file, got %d", len(files))
	}
	if files[0].IsDir() {
		t.Fatalf("expected log file, got directory")
	}
}

func TestNewWithStdoutOnlyDoesNotCreateFile(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Level:         "debug",
		Dir:           dir,
		Project:       "test-project",
		AppID:         "test-app",
		ServerID:      "test-server",
		RetentionDays: 1,
		EnableStdout:  true,
		EnableFile:    false,
	}

	log, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer log.Close()

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir error = %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("expected 0 log files, got %d", len(files))
	}
}

func TestCleanupRemovesExpiredFiles(t *testing.T) {
	dir := t.TempDir()
	oldFile := filepath.Join(dir, "old-app-20220101-00.json")
	if err := os.WriteFile(oldFile, []byte("old log"), 0o644); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}
	oldTime := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatalf("Chtimes error = %v", err)
	}

	cfg := Config{
		Level:         "info",
		Dir:           dir,
		Project:       "test-project",
		AppID:         "test-app",
		ServerID:      "test-server",
		RetentionDays: 1,
	}

	log, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer log.Close()

	log.Cleanup()

	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("expected old file removed, got %v", err)
	}
}
