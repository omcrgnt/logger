package logger

import (
	"context"
	"log/slog"
)

type attrsKey struct{}

// With returns a context that carries structured attributes for subsequent log lines.
// Attributes accumulate across nested With calls. Args are key/value pairs (slog style);
// a trailing key without a value is ignored.
func With(ctx context.Context, args ...any) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	added := argsToAttrs(args)
	if len(added) == 0 {
		return ctx
	}
	prev := attrsFrom(ctx)
	next := make([]slog.Attr, 0, len(prev)+len(added))
	next = append(next, prev...)
	next = append(next, added...)
	return context.WithValue(ctx, attrsKey{}, next)
}

func attrsFrom(ctx context.Context) []slog.Attr {
	if ctx == nil {
		return nil
	}
	v, _ := ctx.Value(attrsKey{}).([]slog.Attr)
	return v
}

func argsToAttrs(args []any) []slog.Attr {
	if len(args) == 0 {
		return nil
	}
	out := make([]slog.Attr, 0, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		key, ok := args[i].(string)
		if !ok {
			continue
		}
		out = append(out, slog.Any(key, args[i+1]))
	}
	return out
}
