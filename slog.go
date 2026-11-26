package logger

import "log/slog"

const (
	defaultLevelValue  = "info"
	defaultFormatValue = "json"
)

func buildSlog(level, format string, out Output) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}
	var base slog.Handler
	switch format {
	case "text":
		base = slog.NewTextHandler(out, opts)
	default:
		base = slog.NewJSONHandler(out, opts)
	}
	return slog.New(&contextHandler{Handler: base})
}

func parseLevel(value string) slog.Leveler {
	switch value {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
