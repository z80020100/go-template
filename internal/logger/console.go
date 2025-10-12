package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"strings"
)

// consoleHandler implements a custom slog.Handler for console-friendly output
type consoleHandler struct {
	writer     io.Writer
	opts       *slog.HandlerOptions
	timeFormat string
	attrs      []slog.Attr // Store attributes from WithAttrs
}

func newConsoleHandler(writer io.Writer, opts *slog.HandlerOptions, timeFormat string) *consoleHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	// Use provided timeFormat or default RFC3339 format with milliseconds
	if timeFormat == "" {
		timeFormat = "2006-01-02T15:04:05.000Z07:00"
	}
	return &consoleHandler{
		writer:     writer,
		opts:       opts,
		timeFormat: timeFormat,
	}
}

func (h *consoleHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *consoleHandler) Handle(_ context.Context, r slog.Record) error {
	timeStr := r.Time.Format(h.timeFormat)
	levelStr := fmt.Sprintf("%-8s", strings.ToUpper(r.Level.String()))

	caller := "unknown"
	if h.opts.AddSource && r.PC != 0 {
		fs := runtime.CallersFrames([]uintptr{r.PC})
		f, _ := fs.Next()
		if f.File != "" {
			// Extract filename from path
			parts := strings.Split(f.File, "/")
			filename := parts[len(parts)-1]
			caller = fmt.Sprintf("%s:%d", filename, f.Line)
		} else if f.Function != "" {
			// Fallback to function name
			parts := strings.Split(f.Function, ".")
			if len(parts) > 0 {
				caller = parts[len(parts)-1]
			}
		}
	}

	var buf strings.Builder
	buf.WriteString(timeStr)
	buf.WriteString(" [")
	buf.WriteString(levelStr)
	buf.WriteString("] ")
	buf.WriteString(caller)
	buf.WriteString(": ")
	buf.WriteString(r.Message)

	for _, attr := range h.attrs {
		buf.WriteString(" ")
		buf.WriteString(attr.Key)
		buf.WriteString("=")
		buf.WriteString(attr.Value.String())
	}

	r.Attrs(func(a slog.Attr) bool {
		buf.WriteString(" ")
		buf.WriteString(a.Key)
		buf.WriteString("=")
		buf.WriteString(a.Value.String())
		return true
	})

	buf.WriteString("\n")

	_, err := h.writer.Write([]byte(buf.String()))
	return err
}

func (h *consoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	copy(newAttrs[len(h.attrs):], attrs)

	return &consoleHandler{
		writer:     h.writer,
		opts:       h.opts,
		timeFormat: h.timeFormat,
		attrs:      newAttrs,
	}
}

func (h *consoleHandler) WithGroup(name string) slog.Handler {
	return &consoleHandler{
		writer:     h.writer,
		opts:       h.opts,
		timeFormat: h.timeFormat,
		attrs:      h.attrs,
	}
}
