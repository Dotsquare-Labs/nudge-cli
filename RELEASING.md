# Releasing

This document describes how releases of the `nudge` CLI are built and published.

## Versioning

We use [Semantic Versioning](https://semver.org/):

- `v0.x.y` during initial development
- `vX.Y.Z` after 1.0 (breaking changes bump the major version)

## How to Release

1. Make sure `main` is clean and all tests pass:

   ```bash
   go test -race ./...
   ```

2. Tag the release:

   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```

3. That's it. GitHub Actions takes over from here.

## What Happens Automatically

When a tag matching `v*` is pushed, the [release workflow](.github/workflows/release.yml) runs:

1. **Tests** run with the race detector to gate the release
2. **GoReleaser** cross-compiles static binaries for:
   - macOS (arm64, amd64)
   - Linux (arm64, amd64)
3. **GitHub Release** is created with:
   - Compiled binaries as tar.gz archives
   - SHA256 checksums file
   - Auto-generated changelog from commit messages
4. **Homebrew formula** is automatically pushed to [Dotsquare-Labs/homebrew-tap](https://github.com/Dotsquare-Labs/homebrew-tap)

## Prerequisites

The following repository secret must be configured in [Settings > Secrets](https://github.com/Dotsquare-Labs/nudge-cli/settings/secrets/actions):

| Secret | Purpose |
|--------|---------|
| `HOMEBREW_TAP_GITHUB_TOKEN` | Fine-grained PAT with write access to `Dotsquare-Labs/homebrew-tap` |

`GITHUB_TOKEN` is provided automatically by GitHub Actions.

## Testing Releases Locally

To verify the GoReleaser config without actually publishing:

```bash
goreleaser release --snapshot --clean
```

This creates binaries in `dist/` without pushing anything.

## Hotfixes

To patch a released version:

1. Branch from the tag: `git checkout -b hotfix/v0.1.1 v0.1.0`
2. Apply the fix and commit
3. Tag: `git tag v0.1.1`
4. Push: `git push origin hotfix/v0.1.1 v0.1.1`
