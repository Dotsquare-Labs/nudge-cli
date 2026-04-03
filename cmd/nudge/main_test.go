package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildBinary compiles the nudge binary into a temp directory and returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "nudge")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = "." // cmd/nudge directory
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}

// mockServer creates a test server that records the request and returns a success response.
func mockServer(t *testing.T) (*httptest.Server, *recordedRequest) {
	t.Helper()
	rec := &recordedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		rec.Method = r.Method
		rec.Path = r.URL.Path
		rec.Token = r.Header.Get("X-Nudge-Token")
		rec.Form = make(map[string]string)
		for k, v := range r.PostForm {
			rec.Form[k] = v[0]
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]any{
			"ok":                true,
			"slug":              "test123",
			"credits_remaining": 99,
		})
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

type recordedRequest struct {
	Method string
	Path   string
	Token  string
	Form   map[string]string
}

func runNudge(t *testing.T, bin string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	return stdout.String(), stderr.String(), exitCode
}

func baseEnv(serverURL, token string) []string {
	env := os.Environ()
	env = append(env, "NUDGE_API_URL="+serverURL)
	env = append(env, "NUDGE_TOKEN="+token)
	return env
}

func TestIntegration_BareMode(t *testing.T) {
	bin := buildBinary(t)
	srv, rec := mockServer(t)

	_, stderr, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"))
	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %s", code, stderr)
	}
	if rec.Token != "ndg_test123" {
		t.Errorf("token = %q, want %q", rec.Token, "ndg_test123")
	}
	if rec.Path != "/nudge" {
		t.Errorf("path = %q, want %q", rec.Path, "/nudge")
	}
	if !strings.Contains(stderr, "nudged!") {
		t.Errorf("stderr = %q, expected to contain 'nudged!'", stderr)
	}
}

func TestIntegration_CommandMode(t *testing.T) {
	bin := buildBinary(t)
	srv, rec := mockServer(t)

	stdout, stderr, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"), "echo", "hello world")
	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "hello world") {
		t.Errorf("stdout = %q, expected to contain 'hello world'", stdout)
	}
	if rec.Form["output"] == "" {
		t.Error("expected output field to be set")
	}
	if rec.Form["exit_code"] != "0" {
		t.Errorf("exit_code = %q, want %q", rec.Form["exit_code"], "0")
	}
	if rec.Form["runtime"] == "" {
		t.Error("expected runtime metadata to be set")
	}
}

func TestIntegration_ExitCodePassthrough(t *testing.T) {
	bin := buildBinary(t)
	srv, _ := mockServer(t)

	_, _, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"), "sh", "-c", "exit 3")
	if code != 3 {
		t.Errorf("exit code = %d, want 3", code)
	}
}

func TestIntegration_CustomMessage(t *testing.T) {
	bin := buildBinary(t)
	srv, rec := mockServer(t)

	_, _, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"), "--message", "Deploy done")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if rec.Form["message"] != "Deploy done" {
		t.Errorf("message = %q, want %q", rec.Form["message"], "Deploy done")
	}
}

func TestIntegration_TokenFlag(t *testing.T) {
	bin := buildBinary(t)
	srv, rec := mockServer(t)

	env := append(os.Environ(), "NUDGE_API_URL="+srv.URL, "NUDGE_TOKEN=ndg_env_token")
	_, _, code := runNudge(t, bin, env, "--token", "ndg_flag_token")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if rec.Token != "ndg_flag_token" {
		t.Errorf("token = %q, want %q (flag should override env)", rec.Token, "ndg_flag_token")
	}
}

func TestIntegration_MissingToken(t *testing.T) {
	bin := buildBinary(t)

	// Remove NUDGE_TOKEN from env.
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "NUDGE_TOKEN=") {
			env = append(env, e)
		}
	}

	_, stderr, code := runNudge(t, bin, env)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "NUDGE_TOKEN") {
		t.Errorf("stderr = %q, expected token error message", stderr)
	}
}

func TestIntegration_Version(t *testing.T) {
	bin := buildBinary(t)

	stdout, _, code := runNudge(t, bin, os.Environ(), "--version")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "nudge") {
		t.Errorf("stdout = %q, expected version info", stdout)
	}
}

func TestIntegration_QuietMode(t *testing.T) {
	bin := buildBinary(t)
	srv, _ := mockServer(t)

	_, stderr, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"), "--quiet")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if strings.Contains(stderr, "nudged!") {
		t.Error("quiet mode should suppress nudge output")
	}
}

func TestIntegration_ApiFailureDoesNotMaskExitCode(t *testing.T) {
	// Server returns 500.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	bin := buildBinary(t)
	_, _, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"), "sh", "-c", "exit 7")
	if code != 7 {
		t.Errorf("exit code = %d, want 7 (API failure should not mask command exit code)", code)
	}
}

func TestIntegration_PipeMode(t *testing.T) {
	bin := buildBinary(t)
	srv, rec := mockServer(t)

	cmd := exec.Command(bin)
	cmd.Env = baseEnv(srv.URL, "ndg_test123")
	cmd.Stdin = strings.NewReader("piped content")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		t.Fatalf("unexpected error: %v; stderr: %s", err, stderr.String())
	}
	if rec.Form["output"] != "piped content" {
		t.Errorf("output = %q, want %q", rec.Form["output"], "piped content")
	}
}

func TestIntegration_HostMetadata(t *testing.T) {
	bin := buildBinary(t)
	srv, rec := mockServer(t)

	_, _, code := runNudge(t, bin, baseEnv(srv.URL, "ndg_test123"))
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if rec.Form["host"] == "" {
		t.Error("expected host metadata to be set")
	}
}
