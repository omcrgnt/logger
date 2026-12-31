# logger — developer guide

Status: draft. Generated for org-wide developer automation; review before converting the PR.

## Purpose

Structured logging on top of `log/slog`, wired into the omcrgnt DI pipeline.
The package is a system resource: `logger/use` blank-import registers the default
`Logger` and `Output` in `unique.Global`. Application code logs through package-level
functions that take a `context.Context`.

## Core types

| Entity | Role |
| --- | --- |
| `Logger` | logging port: `Debug/Info/Warn/Error(ctx, msg, args...)` |
| `Config` | process logger config (`ecfg:"LEVEL"`, `ecfg:"FORMAT"`); `Build()` returns a `Logger` resource |
| `OutputStdoutConfig` / `OutputFileConfig` | output sink configs (`ecfg:"PATH"` for file); `Build()` returns an `Output` resource |
| `DefaultLog()` / `DefaultStdout()` | system default resources registered by `logger/use` |
| `With(ctx, args...)` | attaches structured attributes to ctx; accumulates across nested calls |
| `Default()` | the active `Logger` after Inject; no-op before Inject |
| `FatalStderr(msg, args...)` | fatal record to stderr + exit(1), safe before Inject (v0.22.1+) |

## Usage

Composition root (service or tool `main`):

```go
import _ "github.com/omcrgnt/logger/use"
```

`meta/core/use` already blank-imports `logger/use`; with meta in the catalog this import is not needed separately.

Log with ctx and key/value pairs:

```go
logger.Info(ctx, "started", "port", 8080)
```

Attach request/case attributes once at the start of handling; every later log with that ctx carries them:

```go
ctx = logger.With(ctx, "correlation_id", id, "case_id", caseID)
logger.Info(ctx, "case start")
```

Get the logger through DI where injection is preferred — declare the narrow port in `Deps`:

```go
func (c *Controller) Deps() []any {
    return []any{(*logger.Logger)(nil)}
}
```

Override process defaults from the catalog by building user resources (registration replaces the system default of the same type):

```go
logBuilt, err := cfg.Logger.Build()
outBuilt, err := cfg.LogFile.Build()
unique.Global().Add(outBuilt)
unique.Global().Add(logBuilt)
```

## Rules

1. Register the logger through `logger/use` blank-import at the composition root, or through `meta/core/use`.
2. Log only through package-level functions with a `context.Context` (request ctx or `context.Background()`); pass attributes as key/value pairs.
3. Attach structured attributes once with `logger.With` at the start of a request/case; keys must be strings, args are paired key/value.
4. In services and controllers, obtain the logger via DI: `Deps() []any{(*logger.Logger)(nil)}`.
5. Override config through `Config.Build()` / `OutputFileConfig.Build()` and `unique.Global().Add`; set env-backed fields with `ecfg` tags (`LEVEL`, `FORMAT`, `PATH`).
6. Take `Level`/`Format` values from `proto/gen/go/logger/v1` enums; they are protovalidated before `Build`.
7. Terminate startup failure (error from `app.Run` / `app.Bootstrap`) with `logger.FatalStderr("...", "err", err)`; never `panic(err)` or `log.Fatal`. Note: `FatalStderr` is tagged v0.22.1 (branch `feature/fatal-stderr`, not yet merged to main).

## Integration

- Depends on `res/unique` (registration) and `proto/gen/go` logger/v1 enums (`Level`, `Format`).
- Pipeline position: resources register before Bootstrap; `sdi.Resolve` calls `Inject` (builds the slog handler, activates the logger); `Default()` is usable after Resolve.
- `logger` implements `Logger`; its `Deps` is `(*Output)(nil)` — outputs are wired the same way.
