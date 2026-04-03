package runner

import (
	"strings"
	"testing"
	"time"
)

func TestRun_CapturesStdout(t *testing.T) {
	result, err := Run([]string{"echo", "hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := strings.TrimSpace(result.Stdout); got != "hello" {
		t.Errorf("stdout = %q, want %q", got, "hello")
	}
}

func TestRun_CapturesStderr(t *testing.T) {
	result, err := Run([]string{"sh", "-c", "echo err >&2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := strings.TrimSpace(result.Stderr); got != "err" {
		t.Errorf("stderr = %q, want %q", got, "err")
	}
}

func TestRun_ExitCode(t *testing.T) {
	result, err := Run([]string{"sh", "-c", "exit 42"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 42 {
		t.Errorf("exit code = %d, want 42", result.ExitCode)
	}
}

func TestRun_ExitCodeZero(t *testing.T) {
	result, err := Run([]string{"true"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("exit code = %d, want 0", result.ExitCode)
	}
}

func TestRun_Duration(t *testing.T) {
	result, err := Run([]string{"sleep", "0.1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Duration < 100*time.Millisecond {
		t.Errorf("duration = %v, want >= 100ms", result.Duration)
	}
}

func TestRun_CommandNotFound(t *testing.T) {
	_, err := Run([]string{"nonexistent-command-xyz"})
	if err == nil {
		t.Fatal("expected error for nonexistent command")
	}
}

func TestRun_TruncationAt50KB(t *testing.T) {
	// Generate > 50KB of output.
	// Each line is ~80 chars, 700 lines ≈ 56KB.
	result, err := Run([]string{"sh", "-c", "for i in $(seq 1 700); do printf '%080d\\n' $i; done"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Stdout) > maxCapture {
		t.Errorf("stdout len = %d, want <= %d", len(result.Stdout), maxCapture)
	}
}

func TestBoundedBuffer_UnderLimit(t *testing.T) {
	b := newBoundedBuffer(100)
	b.Write([]byte("hello"))
	if b.String() != "hello" {
		t.Errorf("got %q, want %q", b.String(), "hello")
	}
}

func TestBoundedBuffer_OverLimit(t *testing.T) {
	b := newBoundedBuffer(10)
	b.Write([]byte("0123456789abcdef")) // 16 bytes, limit 10
	got := b.String()
	if len(got) != 10 {
		t.Errorf("len = %d, want 10", len(got))
	}
	// Should keep the last 10 bytes.
	if got != "6789abcdef" {
		t.Errorf("got %q, want %q", got, "6789abcdef")
	}
}

func TestBoundedBuffer_MultipleWrites(t *testing.T) {
	b := newBoundedBuffer(10)
	b.Write([]byte("12345"))
	b.Write([]byte("67890"))
	b.Write([]byte("abc"))
	got := b.String()
	if len(got) != 10 {
		t.Errorf("len = %d, want 10", len(got))
	}
	if got != "4567890abc" {
		// After writes: "1234567890abc" (13 bytes), truncated to last 10.
		t.Errorf("got %q, want %q", got, "4567890abc")
	}
}
