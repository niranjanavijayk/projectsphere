// Package logger builds the structured logger used across the app.
package logger // Part of the "logger" package

// Imports
import (
	"io"
	"log/slog"
	"os"
)

// New returns a JSON logger in production and a readable text logger otherwise.
func New(env string) *slog.Logger {
	// Return the result
	return NewWithWriter(env, os.Stdout)
}

// NewWithWriter is like New but writes to w (handy for tests).
func NewWithWriter(env string, w io.Writer) *slog.Logger {
	// Check the condition
	if env == "production" {
		// Return the result
		return slog.New(slog.NewJSONHandler(w, nil))
	}

	// Return the result
	return slog.New(slog.NewTextHandler(w, nil))
}
