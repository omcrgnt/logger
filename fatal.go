package logger

import (
	"io"
	"log/slog"
	"os"
)

// FatalStderr writes a fatal error record to os.Stderr without using the
// DI-wired logger and terminates the process with exit code 1.
//
// It is safe before logger.Inject, for example in main when app.Run fails
// before the logger resource is wired.
func FatalStderr(msg string, args ...any) {
	writeFatalStderr(os.Stderr, msg, args...)
	os.Exit(1)
}

func writeFatalStderr(w io.Writer, msg string, args ...any) {
	h := slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelError})
	slog.New(h).Error(msg, args...)
}
