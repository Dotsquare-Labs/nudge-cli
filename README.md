# nudge

> Get a text when your script finishes.

[![Go](https://img.shields.io/github/go-mod/go-version/Dotsquare-Labs/nudge-cli)](https://go.dev/)
[![License](https://img.shields.io/github/license/Dotsquare-Labs/nudge-cli)](LICENSE)
[![Release](https://img.shields.io/github/v/release/Dotsquare-Labs/nudge-cli)](https://github.com/Dotsquare-Labs/nudge-cli/releases)
[![CI](https://github.com/Dotsquare-Labs/nudge-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/Dotsquare-Labs/nudge-cli/actions/workflows/ci.yml)

---

## Why

You started a deploy and went to get coffee. You kicked off a 2-hour test suite. You're running a migration and don't want to keep staring at the terminal.

**nudge** wraps your command and sends you a text message when it's done. That's it.

Powered by [nudge.sh](https://nudge.sh) -- sign up, get a token, and never babysit a terminal again.

## Install

### Homebrew (macOS & Linux)

```bash
brew install Dotsquare-Labs/tap/nudge
```

### Go

```bash
go install github.com/Dotsquare-Labs/nudge-cli/cmd/nudge@latest
```

### Download Binary

Grab the latest release for your platform from [GitHub Releases](https://github.com/Dotsquare-Labs/nudge-cli/releases).

```bash
# macOS (Apple Silicon)
curl -sL https://github.com/Dotsquare-Labs/nudge-cli/releases/latest/download/nudge_darwin_arm64.tar.gz | tar xz
sudo mv nudge /usr/local/bin/
```

## Quick Start

```bash
# 1. Set your token (get one at https://nudge.sh)
export NUDGE_TOKEN="ndg_your_token_here"

# 2. Run your command
nudge ./deploy.sh

# 3. Go get coffee. You'll get a text when it's done.
```

## Usage

### Wrap a command

Run any command. nudge captures the output, exit code, and duration, then sends you a text.

```bash
nudge ./my-script.sh
nudge make build
nudge docker compose up --build
```

### Pipe output

Pipe the output of any command to nudge.

```bash
./long-running-job.sh 2>&1 | nudge
cat results.log | nudge
```

### Simple notification

Just send a "done" text with no output attached.

```bash
nudge
```

### Custom message

Override the default SMS text with your own message.

```bash
nudge --message "Deploy finished" ./deploy.sh
```

## CI/CD Examples

### GitHub Actions

```yaml
- name: Run tests
  run: nudge --message "Tests done on ${{ github.repository }}" make test
  env:
    NUDGE_TOKEN: ${{ secrets.NUDGE_TOKEN }}
```

### GitLab CI

```yaml
test:
  script:
    - nudge --message "Pipeline done" make test
  variables:
    NUDGE_TOKEN: $NUDGE_TOKEN
```

### CircleCI

```yaml
- run:
    name: Run tests
    command: nudge --message "Tests done" make test
    environment:
      NUDGE_TOKEN: ${NUDGE_TOKEN}
```

## What Gets Sent

nudge automatically captures and sends the following with each notification:

| Field | Description | Example |
|-------|-------------|---------|
| `output` | stdout (last 50 KB) | `Build succeeded...` |
| `stderr` | stderr (last 50 KB) | `Warning: deprecated...` |
| `exit_code` | Process exit code | `0` |
| `runtime` | Wall-clock duration | `3m42s` |
| `host` | Machine hostname | `macbook-pro.local` |
| `ci` | CI environment | `github-actions` |

Output is viewable at `nudge.sh/o/{slug}` (link included in the SMS when output is present).

## Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--token` | API token (overrides `NUDGE_TOKEN` env var) | - |
| `--message` | Custom SMS notification text | - |
| `--quiet` | Suppress nudge CLI output | `false` |
| `--version` | Print version and exit | - |

## How It Works

```
your-script.sh ──> nudge wraps it ──> captures output ──> POSTs to nudge.sh ──> you get a text
```

1. nudge runs your command, streaming stdout and stderr to the terminal in real time
2. It captures the last 50 KB of each stream, the exit code, and the wall-clock duration
3. It auto-detects hostname and CI environment from environment variables
4. It POSTs everything to the nudge.sh API using your token
5. nudge.sh sends you a text message

**Exit codes are always preserved.** If your script exits with code 1, nudge exits with code 1. A nudge API failure never changes your command's exit code.

## Environment Variables

| Variable | Description |
|----------|-------------|
| `NUDGE_TOKEN` | Your nudge.sh API token (required unless `--token` is used) |
| `NUDGE_API_URL` | Override the API base URL (for development/testing) |

## License

[MIT](LICENSE)
