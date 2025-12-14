package logger

import (
	"log/slog"
	"os"
	"sync"
)

var (
	logger *slog.Logger
	once   sync.Once
)

// Init initializes the global logger.
// If filePath is not empty, logs will be written to the file, otherwise to stdout.
func Init(filePath ...string) {
	once.Do(func() {
		var output *os.File
		var err error
		if len(filePath) > 0 && filePath[0] != "" {
			output, err = os.OpenFile(filePath[0], os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
			if err != nil {
				// If failed to open file, fallback to stdout
				output = os.Stdout
			}
		} else {
			output = os.Stdout
		}
		handler := slog.NewTextHandler(output, nil)
		logger = slog.New(handler)
	})
}

// L returns the global logger.
// Make sure Init has been called before using this.
func L() *slog.Logger {
	if logger == nil {
		Init()
	}
	return logger
}

// Debug logs a debug message.
//
//	i.g.: logger.Debug("Debug info", "key", "value")
func Debug(msg string, args ...any) {
	L().Debug(msg, args...)
}

// Info logs an informational message.
//
//	i.g.: logger.Info("Service started", "port", 8080)
func Info(msg string, args ...any) {
	L().Info(msg, args...)
}

// Warn logs a warning message.
//
//	i.g.: logger.Warn("Something went wrong", "context", "init")
func Warn(msg string, args ...any) {
	L().Warn(msg, args...)
}

// Error logs an error message with support for error and additional fields.
//
//	i.g.: logger.Error("An error occurred", err, "user_id", 123)
func Error(msg string, err error, args ...any) {
	L().Error(msg, append(args, "error", err)...)
}
