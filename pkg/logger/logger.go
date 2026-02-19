package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
)

// Config defines logger behavior.
type Config struct {
	Level  string
	Format string
	Output string
}

var (
	mu           sync.RWMutex
	globalLogger *slog.Logger
	outputCloser io.Closer
	explicitInit bool
)

// Init is a backward-compatible wrapper around InitWithConfig.
//
// Deprecated: use InitWithConfig instead.
func Init(filePath ...string) {
	output := "stdout"
	if len(filePath) > 0 && strings.TrimSpace(filePath[0]) != "" {
		output = filePath[0]
	}

	InitWithConfig(Config{
		Level:  "info",
		Format: "text",
		Output: output,
	})
}

// InitWithConfig initializes the global logger one time explicitly.
// The first explicit init wins. Unknown values fallback to sane defaults.
func InitWithConfig(cfg Config) {
	l, closer := buildLogger(cfg)

	mu.Lock()
	defer mu.Unlock()

	if explicitInit {
		if closer != nil {
			_ = closer.Close()
		}
		return
	}

	if outputCloser != nil {
		_ = outputCloser.Close()
	}

	globalLogger = l
	outputCloser = closer
	explicitInit = true
}

// Close closes logger output when it is a closable file sink.
func Close() error {
	mu.Lock()
	defer mu.Unlock()

	if outputCloser == nil {
		return nil
	}

	err := outputCloser.Close()
	outputCloser = nil
	return err
}

// L returns the global logger.
// If logger is not initialized explicitly, a lazy fallback is created.
func L() *slog.Logger {
	mu.RLock()
	if globalLogger != nil {
		l := globalLogger
		mu.RUnlock()
		return l
	}
	mu.RUnlock()

	mu.Lock()
	defer mu.Unlock()

	if globalLogger == nil {
		globalLogger, outputCloser = buildLogger(Config{
			Level:  "info",
			Format: "text",
			Output: "stdout",
		})
	}

	return globalLogger
}

// With returns a logger with additional structured fields.
func With(args ...any) *slog.Logger {
	return L().With(args...)
}

// Debug logs a debug message.
func Debug(msg string, args ...any) {
	L().Debug(msg, args...)
}

// Info logs an informational message.
func Info(msg string, args ...any) {
	L().Info(msg, args...)
}

// Warn logs a warning message.
func Warn(msg string, args ...any) {
	L().Warn(msg, args...)
}

// Error logs an error message with optional error and extra fields.
func Error(msg string, err error, args ...any) {
	if err != nil {
		args = append(args, "error", err)
	}
	L().Error(msg, args...)
}

func buildLogger(cfg Config) (*slog.Logger, io.Closer) {
	cfg = normalizeConfig(cfg)

	level := parseLevel(cfg.Level)
	handlerOpts := &slog.HandlerOptions{Level: level}

	output, closer := resolveOutput(cfg.Output)

	var handler slog.Handler
	switch cfg.Format {
	case "json":
		handler = slog.NewJSONHandler(output, handlerOpts)
	default:
		handler = slog.NewTextHandler(output, handlerOpts)
	}

	return slog.New(handler), closer
}

func normalizeConfig(cfg Config) Config {
	if strings.TrimSpace(cfg.Level) == "" {
		cfg.Level = "info"
	}

	if strings.TrimSpace(cfg.Format) == "" {
		cfg.Format = "text"
	}
	cfg.Format = strings.ToLower(strings.TrimSpace(cfg.Format))

	if strings.TrimSpace(cfg.Output) == "" {
		cfg.Output = "stdout"
	}
	cfg.Output = strings.TrimSpace(cfg.Output)

	return cfg
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func resolveOutput(output string) (io.Writer, io.Closer) {
	switch strings.ToLower(strings.TrimSpace(output)) {
	case "", "stdout":
		return os.Stdout, nil
	case "stderr":
		return os.Stderr, nil
	default:
		file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return os.Stdout, nil
		}
		return file, file
	}
}
