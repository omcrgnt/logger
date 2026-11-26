package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestWith_attrsAppearInJSON(t *testing.T) {
	out := &testOutput{}
	active = noopLogger{}
	l := DefaultLog().(*logger)
	l.Inject([]any{out})

	ctx := With(context.Background(), "correlation_id", "cid-1", "case_id", "smoke")
	Info(ctx, "case start")

	line := out.buf.String()
	if !strings.Contains(line, `"correlation_id":"cid-1"`) || !strings.Contains(line, `"case_id":"smoke"`) {
		t.Fatalf("expected context attrs in log, got %q", line)
	}
	if !strings.Contains(line, "case start") {
		t.Fatalf("expected message, got %q", line)
	}
}

func TestWith_nestedAccumulates(t *testing.T) {
	out := &testOutput{}
	active = noopLogger{}
	l := DefaultLog().(*logger)
	l.Inject([]any{out})

	ctx := With(context.Background(), "correlation_id", "cid-2")
	ctx = With(ctx, "step", "invite")
	Info(ctx, "sip")

	var got map[string]any
	if err := json.Unmarshal(out.buf.Bytes(), &got); err != nil {
		t.Fatalf("json: %v body=%q", err, out.buf.String())
	}
	if got["correlation_id"] != "cid-2" || got["step"] != "invite" {
		t.Fatalf("attrs=%v", got)
	}
}

func TestWith_nilContextAndEmptyArgs(t *testing.T) {
	ctx := With(nil, "k", "v")
	if ctx == nil {
		t.Fatal("expected non-nil ctx")
	}
	attrs := attrsFrom(ctx)
	if len(attrs) != 1 || attrs[0].Key != "k" {
		t.Fatalf("attrs=%v", attrs)
	}

	base := context.Background()
	if With(base) != base {
		t.Fatal("empty With should return same ctx")
	}
}

func TestWith_skipsBadPairs(t *testing.T) {
	ctx := With(context.Background(), 1, "x", "ok", "yes", "trailing")
	attrs := attrsFrom(ctx)
	if len(attrs) != 1 || attrs[0].Key != "ok" || attrs[0].Value.String() != "yes" {
		t.Fatalf("attrs=%v", attrs)
	}
}

func TestAttrsFrom_nil(t *testing.T) {
	if attrsFrom(nil) != nil {
		t.Fatal("expected nil")
	}
	if attrsFrom(context.Background()) != nil {
		t.Fatal("expected nil")
	}
}

func TestContextHandler_WithAttrsAndGroup(t *testing.T) {
	var buf bytes.Buffer
	h := &contextHandler{Handler: slog.NewJSONHandler(&buf, nil)}
	h = h.WithAttrs([]slog.Attr{slog.String("fixed", "1")}).(*contextHandler)
	h = h.WithGroup("g").(*contextHandler)

	ctx := With(context.Background(), "correlation_id", "cid-3")
	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "grouped", 0)
	if err := h.Handle(ctx, rec); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	if !strings.Contains(s, "cid-3") || !strings.Contains(s, "fixed") {
		t.Fatalf("log=%q", s)
	}
}
