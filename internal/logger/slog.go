package logger

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// slogLogger implements Logger interface using slog
type slogLogger struct {
	logger *slog.Logger
	files  []*os.File // Track opened files for proper cleanup
	isRoot bool       // Only root logger should close files
}

// NewSlogLogger creates a new slog-based logger
func NewSlogLogger(config Config) (Logger, error) {
	opts := &slog.HandlerOptions{
		Level:     convertLevel(config.Level),
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Custom timestamp format
			if a.Key == slog.TimeKey && config.TimeFormat != "" {
				return slog.Attr{
					Key:   slog.TimeKey,
					Value: slog.StringValue(a.Value.Time().Format(config.TimeFormat)),
				}
			}
			return a
		},
	}

	// Track all opened files for cleanup
	var openFiles []*os.File
	var handler slog.Handler

	// Determine output destination and create appropriate handlers
	if config.Output == "file" {
		// Create composite handler with console + multiple log files
		h, files, err := createCompositeHandler(opts, config.TimeFormat)
		if err != nil {
			return nil, err
		}
		handler = h
		openFiles = files
	} else if config.Output == "stderr" {
		// Console output to stderr only
		handler = newConsoleHandler(os.Stderr, opts, config.TimeFormat)
	} else if config.Output == "stdout" {
		// Console output to stdout only
		handler = newConsoleHandler(os.Stdout, opts, config.TimeFormat)
	} else {
		// Single custom file output
		file, err := createLogFile(config.Output)
		if err != nil {
			return nil, err
		}
		handler = slog.NewJSONHandler(file, opts)
		openFiles = append(openFiles, file)
	}

	return &slogLogger{
		logger: slog.New(handler),
		files:  openFiles,
		isRoot: true, // Mark as root logger
	}, nil
}

// convertLevel converts our Level to slog.Level
func convertLevel(level Level) slog.Level {
	switch level {
	case LevelDebug:
		return slog.LevelDebug
	case LevelInfo:
		return slog.LevelInfo
	case LevelWarn:
		return slog.LevelWarn
	case LevelError:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Debug logs a debug message
func (l *slogLogger) Debug(msg string, fields ...Field) {
	l.log(context.Background(), slog.LevelDebug, msg, fields...)
}

// Info logs an info message
func (l *slogLogger) Info(msg string, fields ...Field) {
	l.log(context.Background(), slog.LevelInfo, msg, fields...)
}

// Warn logs a warning message
func (l *slogLogger) Warn(msg string, fields ...Field) {
	l.log(context.Background(), slog.LevelWarn, msg, fields...)
}

// Error logs an error message
func (l *slogLogger) Error(msg string, fields ...Field) {
	l.log(context.Background(), slog.LevelError, msg, fields...)
}

// log is the internal logging method that handles caller tracking correctly
func (l *slogLogger) log(ctx context.Context, level slog.Level, msg string, fields ...Field) {
	if !l.logger.Enabled(ctx, level) {
		return
	}

	// Get caller information
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:]) // Skip: runtime.Callers -> log -> Debug/Info/etc
	pc := pcs[0]

	// Create a new record with the current time, level, message, and caller PC
	r := slog.NewRecord(time.Now(), level, msg, pc)

	// Add attributes from fields
	for _, field := range fields {
		r.AddAttrs(slog.Any(field.Key, field.Value))
	}

	// Handle the record
	_ = l.logger.Handler().Handle(ctx, r)
}

// With creates a new logger with additional fields
// Note: The returned logger shares file handles with the parent logger.
// Only call Close() on the root logger (returned by New/NewDefault), not on child loggers.
func (l *slogLogger) With(fields ...Field) Logger {
	attrs := make([]any, 0, len(fields)*2)
	for _, field := range fields {
		attrs = append(attrs, field.Key, field.Value)
	}
	return &slogLogger{
		logger: l.logger.With(attrs...),
		files:  l.files, // Share file handles with parent
		isRoot: false,   // Child logger should not close files
	}
}

// Close closes all opened file handles and releases resources
// Only root loggers (created by New/NewDefault) will actually close files.
// Child loggers (created by With) will not close files to prevent premature closure.
func (l *slogLogger) Close() error {
	// Only root logger should close files
	if !l.isRoot {
		return nil
	}

	var lastErr error
	for _, f := range l.files {
		if f != nil {
			if err := f.Close(); err != nil {
				lastErr = err // Keep track of the last error
			}
		}
	}
	return lastErr
}

// createLogFile creates a log file and ensures the directory exists
func createLogFile(filePath string) (*os.File, error) {
	// Convert to absolute path relative to project root
	absPath := resolveLogPath(filePath)

	// Create directory if it doesn't exist
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	// Create or open file for appending
	file, err := os.OpenFile(absPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return file, nil
}

// resolveLogPath resolves log file path relative to project root (containing go.mod)
func resolveLogPath(path string) string {
	// If already absolute, return as-is
	if filepath.IsAbs(path) {
		return path
	}

	// Find project root by looking for go.mod
	if root := findGoMod(); root != "" {
		return filepath.Join(root, path)
	}

	// Fallback to current working directory
	if wd, err := os.Getwd(); err == nil {
		return filepath.Join(wd, path)
	}

	return path
}

// findGoMod searches for go.mod starting from current directory
func findGoMod() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for dir != "/" && dir != "." {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}
