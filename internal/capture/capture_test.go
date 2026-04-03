package capture

import (
	"strings"
	"testing"
)

func TestStdin_ReadsInput(t *testing.T) {
	r := strings.NewReader("hello world")
	got, err := Stdin(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello world" {
		t.Errorf("got %q, want %q", got, "hello world")
	}
}

func TestStdin_TruncatesAt50KB(t *testing.T) {
	big := strings.Repeat("x", 100*1024) // 100 KB
	r := strings.NewReader(big)
	got, err := Stdin(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 50*1024 {
		t.Errorf("len = %d, want %d", len(got), 50*1024)
	}
}

func TestStdin_EmptyInput(t *testing.T) {
	r := strings.NewReader("")
	got, err := Stdin(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}
