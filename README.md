# DevKit

A small Go CLI toolkit for everyday developer checks — project type detection, git status, port availability, network connectivity, and common toolchain presence.

## Requirements

- [Go](https://go.dev/) 1.26+

Some commands also expect tools on your `PATH` when you use them:

- `git` — for `git` / `project`
- `node`, `docker` — for `check`

## Install / run

From the repo root:

```bash
go run . <command> [args]
```

Or build a binary:

```bash
go build -o devkit .
./devkit <command> [args]
```

Install from GitHub:

```bash
go install github.com/popey17/devkit@latest
```

## Commands

| Command | Description |
| --- | --- |
| `hello [name]` | Print a welcome banner (default name: `Leo`) |
| `project [path]` | Detect project type and show git status (default path: `.`) |
| `git [path]` | Show current branch and modified file count |
| `port <port>` | Check whether a TCP port on `localhost` is in use |
| `net` | Probe outbound HTTPS connectivity |
| `check` | Concurrently verify Node, Git, Go, Docker, and network |
| `help` | Print usage |

### Examples

```bash
go run . hello
go run . hello Ada

go run . project
go run . project ../my-app

go run . git
go run . port 3000
go run . net
go run . check
```

## What each command does

### `project`

Inspects a directory and reports:

- **Type**: `go`, `node`, `mixed`, or `unknown` (from `go.mod` / `package.json`)
- **Name** and **framework** when `package.json` is present (Next.js, Expo)
- **Package manager** from lockfiles (`npm`, `yarn`, `pnpm`)
- **Git status** (branch + modified file count)

### `check`

Runs checks in parallel and prints pass/fail for:

- Node (`node --version`)
- Git (`git --version`)
- Go (`go version`)
- Docker (`docker --version`)
- Network (HTTPS request to `example.com`)

### `port`

Attempts a TCP dial to `localhost:<port>` with a short timeout and reports whether the port looks free or already in use.

### `net`

Performs a timed HTTPS GET to `https://www.example.com` and reports success or failure.

## Project layout

```
.
├── main.go                 # CLI entrypoint and command switch
└── internal/
    ├── check/              # Toolchain + network environment checks
    ├── git/                # Branch and dirty-file status
    ├── net/                # Outbound connectivity probe
    ├── port/               # Local TCP port check
    └── project/            # Project type / Node metadata detection
```

## License

No license file is included yet. Add one if you plan to distribute this project.
