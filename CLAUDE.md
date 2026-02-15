# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`owl` is a Go CLI tool for exploring OpenAPI spec files from the terminal. It parses specs with `pb33f/libopenapi` and uses `urfave/cli/v3` for subcommand routing.

## Commands

Build, lint, and test via [Task](https://taskfile.dev/):

```bash
task build          # go build -o owl .
task lint           # golangci-lint run
task test           # go test -v ./...
task test:coverage  # tests + coverage report
task fmt            # go fmt + goimports
task ci             # tidy → fmt → vet → lint → test → build (all checks)
```

Manual run: `go run . <subcommand> [flags]`

Global flags: `--file / -f` (spec path, or set `OWL_SPEC` env var), `--output / -o` (text|json|yaml).

Tests exist for all subcommands and helpers. Run with `task test`.

## Architecture

Single `main` package (all files are `package main`).

### Subcommands

`tags`, `ls`, `search`, `show` — all registered in `main.go`.

Each subcommand follows this pattern:

- `xxxCommand() *cli.Command` — returns the command definition (flags, usage, action)
- `runXxx(cmd, doc, ...)` — command logic, receives the parsed `*v3high.Document`

### Key files

| File | Role |
|------|------|
| `main.go` | CLI app definition and subcommand registration |
| `spec.go` | Spec loading. Auto-detects `openapi.yaml/yml/json` or `swagger.*` in cwd when `--file` is omitted |
| `output.go` | Output handling. Dual-mode: `table` struct (text) and `printStructured()` (json/yaml) |
| `show.go` | `show` command. `renderSchema()` handles circular `$ref`s. `showStructured()` for rich structured output |
| `tags.go` | Shared helpers: `getOperations()`, `getMethodOperations()`, `containsTag()` |
| `operations.go` | Generic operation helpers |
| `ls.go` | `ls` command |
| `search.go` | `search` command |

## Conventions

- **Output**: Tabular data goes through the `table` struct or `printStructured()`/`showStructured()`. Do not use raw `fmt.Print` for user-facing output.
- **HTTP method colors**: Centralized in `methodColor()` (`output.go`).
- **Adding subcommands**: Register in `main.go` and follow the `xxxCommand()` / `runXxx()` split.
- **Import order**: stdlib → external → `github.com/rmakiyama/owl` (enforced by goimports local-prefixes).
- **Linting**: Uses `golangci-lint`. Enabled linters: misspell, unconvert, unparam, gocritic, revive, errorlint. Run with `task lint`.
