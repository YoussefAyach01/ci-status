# ci-status

A tiny Go CLI that prints the latest GitHub Actions workflow run for one or
more repositories, so you can check "did the deploy pass?" across several
repos without opening GitHub. Built as a first project in Go.

```
$ ci-status YoussefAyach01/portfolio YoussefAyach01/ci-status
YoussefAyach01/portfolio       [OK  ] success    main                 Reposition identity...
YoussefAyach01/ci-status       [OK  ] success    main                 Add release workflow
```

## Why

Part of a personal DevOps skill-building sprint — this one's the "learn a new
language" slot. Real problem it solves: after pushing to several repos with
their own CI/CD, checking each one's Actions tab by hand is slow. This gives
a one-line status across all of them, and can poll (`--watch`) until they
finish, which is handy right after a deploy push.

## Install

Requires Go 1.27+.

```bash
go build -o ci-status .
```

Or run directly:

```bash
go run . owner/repo
```

## Usage

```bash
export GITHUB_TOKEN=$(gh auth token)   # or any PAT with actions:read
ci-status owner/repo [owner/repo...]
ci-status --watch owner/repo           # poll every 10s until the run completes
```

Exit code is non-zero if any repo's latest run failed or errored, so it's
usable as a CI/deploy-script gate too.

## Configuration

Copy `.env.example` to `.env` and fill in `GITHUB_TOKEN`, or export it
directly in your shell. If you have the GitHub CLI installed and are logged
in, `export GITHUB_TOKEN=$(gh auth token)` works without creating a new
token.

## Development

```bash
go vet ./...
go test ./...
gofmt -l .        # should print nothing
```

## Deployment

Ships as a GitHub Release binary rather than a hosted service — see
`.github/workflows/release.yml`. Push a tag like `v0.1.0` to trigger a build
for linux/macOS/Windows and attach the binaries to a GitHub Release.

## What I'd add next

- JSON output mode for scripting.
- Filter to a specific workflow file, not just "most recent run overall".
