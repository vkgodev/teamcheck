package logger

import (
	"fmt"
	"log/slog"
	"os"
)

// New create slog Logger
func New(level, format string) (*slog.Logger, error) {
	var levelLog slog.Level

	if err := levelLog.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("failed to unmarshal level: %w", err)
	}

	var logHandler slog.Handler

	switch format {
	case "json":
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: levelLog})
	case "text":
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: levelLog})
	default:
		return nil, fmt.Errorf("unknown format: %s", format)
	}

	out := slog.New(logHandler)

	return out, nil
}
