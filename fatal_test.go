package logger

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestWriteFatalStderr(t *testing.T) {
	var buf bytes.Buffer
	writeFatalStderr(&buf, "app run failed", "err", errors.New("boom"))

	out := buf.String()
	if !strings.Contains(out, "level=ERROR") {
		t.Fatalf("expected ERROR level, got %q", out)
	}
	if !strings.Contains(out, "app run failed") {
		t.Fatalf("expected message, got %q", out)
	}
	if !strings.Contains(out, "err=boom") {
		t.Fatalf("expected error attr, got %q", out)
	}
}

func TestFatalStderr_exitsWithCodeOne(t *testing.T) {
	if os.Getenv("LOGGER_FATAL_STDERR_HELPER") == "1" {
		FatalStderr("app run failed", "err", errors.New("boom"))
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestFatalStderr_exitsWithCodeOne$")
	cmd.Env = append(os.Environ(), "LOGGER_FATAL_STDERR_HELPER=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected exit error, got %v", err)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d", exitErr.ExitCode())
	}
	out := stderr.String()
	if !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "app run failed") {
		t.Fatalf("expected fatal line on stderr, got %q", out)
	}
}
