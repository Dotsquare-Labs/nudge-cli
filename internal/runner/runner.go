package runner

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

const maxCapture = 50 * 1024 // 50 KB

// Result holds the output and metadata from a command execution.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Duration time.Duration
}

// Run executes the given command, streaming stdout/stderr to the terminal
// in real time while capturing the last 50 KB of each stream.
func Run(args []string) (*Result, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = os.Stdin

	stdoutBuf := newBoundedBuffer(maxCapture)
	stderrBuf := newBoundedBuffer(maxCapture)

	cmd.Stdout = io.MultiWriter(os.Stdout, stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, stderrBuf)

	// Forward signals to the child process.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	start := time.Now()

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	// Forward signals in a goroutine.
	go func() {
		for sig := range sigCh {
			if cmd.Process != nil {
				_ = cmd.Process.Signal(sig)
			}
		}
	}()

	err := cmd.Wait()
	duration := time.Since(start)

	signal.Stop(sigCh)
	close(sigCh)

	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, err
		}
	}

	return &Result{
		Stdout:   stdoutBuf.String(),
		Stderr:   stderrBuf.String(),
		ExitCode: exitCode,
		Duration: duration,
	}, nil
}

// boundedBuffer keeps the last maxSize bytes written to it.
type boundedBuffer struct {
	data    []byte
	maxSize int
}

func newBoundedBuffer(maxSize int) *boundedBuffer {
	return &boundedBuffer{maxSize: maxSize}
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	if len(b.data) > b.maxSize {
		// Keep only the last maxSize bytes.
		b.data = b.data[len(b.data)-b.maxSize:]
	}
	return len(p), nil
}

func (b *boundedBuffer) String() string {
	return string(b.data)
}
