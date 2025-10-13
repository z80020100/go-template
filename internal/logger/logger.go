package logger

// Level represents log levels
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// Field represents a structured logging field
type Field struct {
	Key   string
	Value interface{}
}

// Logger defines the logging interface
type Logger interface {
	// Basic logging methods
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)

	// Create logger with additional fields
	With(fields ...Field) Logger

	// Close closes any open file handles and releases resources
	Close() error
}

// Config holds logger configuration
type Config struct {
	Level      Level  `json:"level"`
	Output     string `json:"output"`     // "stdout", "stderr", or "file" for composite output
	TimeFormat string `json:"timeFormat"` // custom time format
}

// DefaultConfig returns default logger configuration
func DefaultConfig() Config {
	return Config{
		Level:      LevelInfo,
		Output:     "file",
		TimeFormat: "2006-01-02T15:04:05.000Z07:00",
	}
}

// New creates a new logger with the given configuration
// Currently uses slog, but designed to be easily replaceable
func New(config Config) (Logger, error) {
	return NewSlogLogger(config)
}

// NewDefault creates a new logger with default configuration
func NewDefault() (Logger, error) {
	return New(DefaultConfig())
}

// Helper functions for creating fields

// Any creates a field with any value type
func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}
