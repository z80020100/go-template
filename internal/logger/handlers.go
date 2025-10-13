package logger

import (
	"context"
	"log/slog"
	"os"
)

// compositeHandler handles logging to multiple destinations (console + files)
// It combines both multi-handler and level-based file handler functionality
type compositeHandler struct {
	console  slog.Handler // Console output (always)
	appLog   slog.Handler // Text format log (all levels)
	jsonLog  slog.Handler // JSON format log (all levels)
	errorLog slog.Handler // Text format log (errors only)
}

func createCompositeHandler(opts *slog.HandlerOptions, timeFormat string) (slog.Handler, []*os.File, error) {
	// Create console handler (stdout)
	consoleHandler := newConsoleHandler(os.Stdout, opts, timeFormat)

	// Create log files
	appFile, err := createLogFile("logs/app.log")
	if err != nil {
		return nil, nil, err
	}

	jsonFile, err := createLogFile("logs/app.json.log")
	if err != nil {
		appFile.Close()
		return nil, nil, err
	}

	errorFile, err := createLogFile("logs/error.log")
	if err != nil {
		appFile.Close()
		jsonFile.Close()
		return nil, nil, err
	}

	// Create file handlers
	handler := &compositeHandler{
		console:  consoleHandler,
		appLog:   newConsoleHandler(appFile, opts, timeFormat),   // Text format
		jsonLog:  slog.NewJSONHandler(jsonFile, opts),            // JSON format
		errorLog: newConsoleHandler(errorFile, opts, timeFormat), // Text format (errors only)
	}

	files := []*os.File{appFile, jsonFile, errorFile}
	return handler, files, nil
}

func (h *compositeHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.console.Enabled(ctx, level)
}

func (h *compositeHandler) Handle(ctx context.Context, r slog.Record) error {
	// Console output (all levels)
	if err := h.console.Handle(ctx, r); err != nil {
		return err
	}

	// app.log - text format (all levels)
	if h.appLog != nil {
		if err := h.appLog.Handle(ctx, r); err != nil {
			return err
		}
	}

	// app.json.log - JSON format (all levels)
	if h.jsonLog != nil {
		if err := h.jsonLog.Handle(ctx, r); err != nil {
			return err
		}
	}

	// error.log - text format (errors only)
	if h.errorLog != nil && r.Level >= slog.LevelError {
		if err := h.errorLog.Handle(ctx, r); err != nil {
			return err
		}
	}

	return nil
}

func (h *compositeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandler := &compositeHandler{
		console: h.console.WithAttrs(attrs),
	}
	if h.appLog != nil {
		newHandler.appLog = h.appLog.WithAttrs(attrs)
	}
	if h.jsonLog != nil {
		newHandler.jsonLog = h.jsonLog.WithAttrs(attrs)
	}
	if h.errorLog != nil {
		newHandler.errorLog = h.errorLog.WithAttrs(attrs)
	}
	return newHandler
}

func (h *compositeHandler) WithGroup(name string) slog.Handler {
	newHandler := &compositeHandler{
		console: h.console.WithGroup(name),
	}
	if h.appLog != nil {
		newHandler.appLog = h.appLog.WithGroup(name)
	}
	if h.jsonLog != nil {
		newHandler.jsonLog = h.jsonLog.WithGroup(name)
	}
	if h.errorLog != nil {
		newHandler.errorLog = h.errorLog.WithGroup(name)
	}
	return newHandler
}
