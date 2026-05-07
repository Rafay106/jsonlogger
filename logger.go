package jsonlogger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// Log is the shared logger instance used across the application.
var Log zerolog.Logger

// Logger manages structured logging with hourly file rotation and retention cleanup.
type Logger struct {
	level        zerolog.Level
	logFile      *os.File
	ticker       *time.Ticker
	mu           sync.Mutex
	lastHour     int
	logDir       string
	enableStdout bool
	enableFile   bool

	Project  string
	AppID    string
	ServerID string

	retentionDays int
}

// Config holds logger initialization parameters.
type Config struct {
	Level         string `yaml:"level"`
	Dir           string `yaml:"dir"`
	Project       string `yaml:"project"`
	AppID         string `yaml:"appId"`
	ServerID      string `yaml:"serverId"`
	RetentionDays int    `yaml:"retentionDays"`
	EnableStdout  bool   `yaml:"enableStdout"`
	EnableFile    bool   `yaml:"enableFile"`
}

// New initializes a Logger with hourly rotation and cleanup.
func New(cfg Config) (*Logger, error) {
	l := &Logger{
		logDir:        cfg.Dir,
		Project:       cfg.Project,
		AppID:         cfg.AppID,
		ServerID:      cfg.ServerID,
		retentionDays: cfg.RetentionDays,
		enableStdout:  cfg.EnableStdout,
		enableFile:    cfg.EnableFile,
	}

	if l.logDir == "" {
		l.logDir = "logs"
	}
	if l.retentionDays <= 0 {
		l.retentionDays = 7
	}

	if !l.enableStdout && !l.enableFile {
		l.enableStdout = true
		l.enableFile = true
	}

	switch strings.ToLower(cfg.Level) {
	case "debug":
		l.level = zerolog.DebugLevel
	case "warn":
		l.level = zerolog.WarnLevel
	case "error":
		l.level = zerolog.ErrorLevel
	case "trace":
		l.level = zerolog.TraceLevel
	default:
		l.level = zerolog.InfoLevel
	}

	now := time.Now()
	l.lastHour = now.Hour()

	if l.enableFile {
		if err := l.openLogFile(now); err != nil {
			return nil, err
		}
	}

	l.buildLogger()

	if l.enableFile {
		l.ticker = time.NewTicker(1 * time.Minute)
		go l.rotationLoop()
		go l.Cleanup()
	}

	return l, nil
}

func (l *Logger) openLogFile(now time.Time) error {
	if err := os.MkdirAll(l.logDir, os.ModePerm); err != nil {
		return fmt.Errorf("create log dir: %w", err)
	}

	filename := fmt.Sprintf("%s-%s-%02d.json", l.AppID, now.Format("20060102"), now.Hour())
	path := filepath.Join(l.logDir, filename)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}

	if l.logFile != nil {
		_ = l.logFile.Close()
	}
	l.logFile = f
	return nil
}

func (l *Logger) buildLogger() {
	writers := make([]io.Writer, 0, 2)
	if l.enableStdout {
		writers = append(writers, os.Stdout)
	}
	if l.enableFile && l.logFile != nil {
		writers = append(writers, l.logFile)
	}
	if len(writers) == 0 {
		writers = append(writers, os.Stdout)
	}

	Log = zerolog.New(io.MultiWriter(writers...)).
		Level(l.level).
		With().
		Timestamp().
		Str("project", l.Project).
		Str("appId", l.AppID).
		Str("serverId", l.ServerID).
		Logger()
}

func (l *Logger) rotationLoop() {
	for range l.ticker.C {
		now := time.Now()
		l.mu.Lock()
		if now.Hour() != l.lastHour {
			l.lastHour = now.Hour()
			if err := l.openLogFile(now); err != nil {
				fmt.Fprintf(os.Stderr, "log rotate error: %v\n", err)
			} else {
				l.buildLogger()
			}
			if now.Hour() == 0 {
				go l.Cleanup()
			}
		}
		l.mu.Unlock()
	}
}

func (l *Logger) Cleanup() {
	l.mu.Lock()
	dir := l.logDir
	days := l.retentionDays
	l.mu.Unlock()

	cutoff := time.Now().AddDate(0, 0, -days)

	entries, err := os.ReadDir(dir)
	if err != nil {
		Log.Error().Err(err).Str("dir", dir).Msg("log cleanup: failed to read dir")
		return
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	removed := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			path := filepath.Join(dir, entry.Name())
			if err := os.Remove(path); err != nil {
				Log.Warn().Err(err).Str("file", path).Msg("log cleanup: failed to remove")
			} else {
				removed++
			}
		}
	}

	if removed > 0 {
		Log.Info().Int("removed", removed).Int("retentionDays", days).Msg("log cleanup complete")
	}
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.ticker != nil {
		l.ticker.Stop()
	}
	if l.logFile != nil {
		_ = l.logFile.Close()
	}
}
