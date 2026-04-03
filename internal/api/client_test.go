package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestSend_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte(`{"ok":true,"slug":"abc123","credits_remaining":42}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	resp, err := c.Send("ndg_test", Payload{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK {
		t.Fatal("expected ok=true")
	}
	if resp.Slug != "abc123" {
		t.Errorf("slug = %q, want %q", resp.Slug, "abc123")
	}
	if resp.CreditsRemaining != 42 {
		t.Errorf("credits_remaining = %d, want 42", resp.CreditsRemaining)
	}
}

func TestSend_NoCredits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(402)
		w.Write([]byte(`{"ok":false,"error":"No credits remaining"}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	resp, err := c.Send("ndg_test", Payload{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.OK {
		t.Fatal("expected ok=false")
	}
	if resp.Error != "No credits remaining" {
		t.Errorf("error = %q, want %q", resp.Error, "No credits remaining")
	}
}

func TestSend_InvalidToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"ok":false,"error":"Invalid token"}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	resp, err := c.Send("ndg_bad", Payload{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.OK {
		t.Fatal("expected ok=false")
	}
	if resp.Error != "Invalid token" {
		t.Errorf("error = %q, want %q", resp.Error, "Invalid token")
	}
}

func TestSend_RateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{"ok":false,"error":"Rate limit exceeded"}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	resp, err := c.Send("ndg_test", Payload{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Error != "Rate limit exceeded" {
		t.Errorf("error = %q, want %q", resp.Error, "Rate limit exceeded")
	}
}

func TestSend_NetworkError(t *testing.T) {
	c := NewClientWithBaseURL("http://127.0.0.1:1") // nothing listening
	_, err := c.Send("ndg_test", Payload{})
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
}

func TestSend_FormFields(t *testing.T) {
	var gotForm url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		gotForm = r.PostForm
		w.Write([]byte(`{"ok":true,"slug":"x","credits_remaining":1}`))
	}))
	defer srv.Close()

	exitCode := 1
	c := NewClientWithBaseURL(srv.URL)
	_, err := c.Send("ndg_test", Payload{
		Output:   "hello stdout",
		Stderr:   "hello stderr",
		ExitCode: &exitCode,
		Message:  "custom msg",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checks := map[string]string{
		"output":    "hello stdout",
		"stderr":    "hello stderr",
		"exit_code": "1",
		"message":   "custom msg",
	}
	for key, want := range checks {
		got := gotForm.Get(key)
		if got != want {
			t.Errorf("form[%q] = %q, want %q", key, got, want)
		}
	}
}

func TestSend_MetadataAsTopLevelFields(t *testing.T) {
	var gotForm url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		gotForm = r.PostForm
		w.Write([]byte(`{"ok":true,"slug":"x","credits_remaining":1}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	_, err := c.Send("ndg_test", Payload{
		Metadata: map[string]string{
			"host":    "myhost",
			"ci":      "github-actions",
			"runtime": "3m42s",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checks := map[string]string{
		"host":    "myhost",
		"ci":      "github-actions",
		"runtime": "3m42s",
	}
	for key, want := range checks {
		got := gotForm.Get(key)
		if got != want {
			t.Errorf("form[%q] = %q, want %q", key, got, want)
		}
	}
}

func TestSend_Headers(t *testing.T) {
	var gotHeaders http.Header

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header
		w.Write([]byte(`{"ok":true,"slug":"x","credits_remaining":1}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	_, err := c.Send("ndg_testtoken", Payload{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := gotHeaders.Get("X-Nudge-Token"); got != "ndg_testtoken" {
		t.Errorf("X-Nudge-Token = %q, want %q", got, "ndg_testtoken")
	}
	if got := gotHeaders.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
		t.Errorf("Content-Type = %q, want %q", got, "application/x-www-form-urlencoded")
	}
	if got := gotHeaders.Get("User-Agent"); got == "" {
		t.Error("User-Agent header is empty")
	}
}

func TestSend_EmptyPayloadOmitsFields(t *testing.T) {
	var gotForm url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		gotForm = r.PostForm
		w.Write([]byte(`{"ok":true,"slug":"x","credits_remaining":1}`))
	}))
	defer srv.Close()

	c := NewClientWithBaseURL(srv.URL)
	_, err := c.Send("ndg_test", Payload{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, key := range []string{"output", "stderr", "exit_code", "message"} {
		if _, exists := gotForm[key]; exists {
			t.Errorf("empty payload should not send %q field", key)
		}
	}
}
