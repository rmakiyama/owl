# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`owl` is a Go CLI tool for exploring OpenAPI spec files from the terminal. It parses specs with `pb33f/libopenapi` and uses `urfave/cli/v3` for subcommand routing.

## Build & Run

```bash
go build -o owl .
go run . <subcommand> [flags]
```

Global flags: `--file / -f` (spec path, or set `OWL_SPEC` env var), `--output / -o` (text|json|yaml).

No tests exist yet. When added, use `go test ./...`.

## Architecture

Single `main` package. Each subcommand follows a consistent pattern:

- `xxxCommand() *cli.Command` — returns the command definition (flags, usage, action)
- `runXxx(cmd, doc, ...)` — contains the command logic, receives the parsed `*v3high.Document`

Spec loading (`spec.go`) auto-detects `openapi.yaml/yml/json` or `swagger.*` in the working directory when `--file` is not specified.

Output (`output.go`) is dual-mode: `text` renders a colored `table` struct, while `json`/`yaml` goes through `printStructured()`. The `show` command has its own `showStructured()` for richer structured output.

Schema rendering in `show.go` is recursive via `renderSchema()`, which tracks visited pointers to handle circular `$ref`s.

Shared helpers `getOperations()`, `getMethodOperations()`, and `containsTag()` live in `tags.go` and are used across subcommands.

## Conventions

- All output to the user goes through the `table` struct or `printStructured()`/`showStructured()` — do not use raw `fmt.Print` for tabular data.
- HTTP method coloring is centralized in `methodColor()` (`output.go`).
- When adding a new subcommand, register it in `main.go` and follow the `xxxCommand()` / `runXxx()` split.
