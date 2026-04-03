package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Dotsquare-Labs/nudge-cli/internal/api"
	"github.com/Dotsquare-Labs/nudge-cli/internal/capture"
	"github.com/Dotsquare-Labs/nudge-cli/internal/detect"
	"github.com/Dotsquare-Labs/nudge-cli/internal/runner"
)

// Set at build time via ldflags.
var (
	version = "dev"
	commit  = "none"
)

func main() {
	os.Exit(run())
}

func run() int {
	// Inject version into the API client.
	api.Version = version

	fs := flag.NewFlagSet("nudge", flag.ContinueOnError)
	tokenFlag := fs.String("token", "", "nudge.sh API token (overrides NUDGE_TOKEN env var)")
	messageFlag := fs.String("message", "", "custom notification message")
	quietFlag := fs.Bool("quiet", false, "suppress nudge CLI output")
	versionFlag := fs.Bool("version", false, "print version and exit")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `nudge - Get a text when your script finishes.

Usage:
  nudge [flags] [command] [args...]

Examples:
  nudge ./my-script.sh                        Run a command, get nudged when done
  echo "hello" | nudge                        Pipe output as notification
  nudge                                       Simple done notification
  nudge --message "Deploy finished" ./deploy  Custom message

Flags:
`)
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
Environment:
  NUDGE_TOKEN    API token from nudge.sh (required unless --token is set)

Get your token at https://nudge.sh
`)
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 1
	}

	if *versionFlag {
		fmt.Printf("nudge %s (%s)\n", version, commit)
		return 0
	}

	// Resolve token.
	token := *tokenFlag
	if token == "" {
		token = os.Getenv("NUDGE_TOKEN")
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, "Error: NUDGE_TOKEN not set. Get your token at https://nudge.sh")
		return 1
	}

	args := fs.Args()
	metadata := detect.Metadata()
	payload := api.Payload{
		Message:  *messageFlag,
		Metadata: metadata,
	}

	exitCode := 0

	switch {
	case len(args) > 0:
		// Command mode: run the command, capture output.
		result, err := runner.Run(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "nudge: %s\n", err)
			return 127
		}
		exitCode = result.ExitCode
		payload.Output = result.Stdout
		payload.Stderr = result.Stderr
		payload.ExitCode = &result.ExitCode
		metadata["runtime"] = formatDuration(result.Duration)

	case isPipe():
		// Pipe mode: read stdin as output.
		output, err := capture.Stdin(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "nudge: reading stdin: %s\n", err)
			return 1
		}
		payload.Output = output

	default:
		// Bare mode: simple notification.
	}

	// Send the nudge.
	client := api.NewClient()
	resp, err := client.Send(token, payload)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nudge: could not reach nudge.sh: %s\n", err)
		return exitCode // Don't mask the wrapped command's exit code.
	}

	if !*quietFlag {
		if resp.OK {
			fmt.Fprintf(os.Stderr, "nudged! (%d credits remaining)\n", resp.CreditsRemaining)
		} else {
			fmt.Fprintf(os.Stderr, "nudge: %s\n", resp.Error)
		}
	}

	return exitCode
}

// isPipe returns true if stdin is a pipe (not a terminal).
func isPipe() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) == 0
}

// formatDuration formats a duration as a human-readable string.
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	if d < time.Hour {
		return fmt.Sprintf("%dm%ds", m, s)
	}
	h := int(d.Hours())
	m = m % 60
	return fmt.Sprintf("%dh%dm%ds", h, m, s)
}
