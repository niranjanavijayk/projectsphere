// Package logger builds the structured logger used across the app.
package logger

import (
	"io"
	"log/slog"
	"os"
)

// New returns a JSON logger in production and a readable text logger otherwise.
func New(env string) *slog.Logger {
	return NewWithWriter(env, os.Stdout)
}

// NewWithWriter is like New but writes to w (handy for tests).
func NewWithWriter(env string, w io.Writer) *slog.Logger {
	if env == "production" {
		return slog.New(slog.NewJSONHandler(w, nil))
	}
	return slog.New(slog.NewTextHandler(w, nil))
}
