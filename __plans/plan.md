# t-dev: build plan

Module: github.com/omerawwad/t (binary: t-dev).
Stack: Go 1.23+, Cobra (commands and completion), YAML config at ~/.config/t-dev/config.yaml, testify, golangci-lint, GoReleaser.
Layout: cmd/t-dev/main.go, internal/cli (one file per tool), internal/project, internal/tmux, internal/config, internal/sysdeps.
Adding a tool means adding one package and one `Register(root)` call, so the project can grow.

## Phase 1: Foundation
- go mod init, Cobra root command, `version` subcommand, Makefile (build/test/lint), .golangci.yml
- Config loader with defaults built in: projects root (~/projects), directories, files, tmux windows
- GitHub Actions CI: lint, test, build

## Phase 2: `t-dev project --create`
- Ask for the name (or take it as an argument), check it, refuse if it already exists
- Create repo/code, utils, .s, plus __plan.md, __tasks.md and __notes.md, all from config
- .s holds secrets (.env.production etc.): create it with 0700, files inside with 0600
- No `git init`; unit tests use a temporary directory

## Phase 3: `t-dev project --list`
- List project folders under the root, sorted, with an optional `--long` (last modified)

## Phase 4: `t-dev project <name>` (tmux)
- sysdeps: find tmux; if it's missing, detect apt/dnf/pacman/brew and install after asking the user (no silent sudo)
- If a session named after the project exists, attach (or switch-client when already inside tmux)
- Otherwise create windows c, main and server from config, each in its configured directory
- Tests: tmux calls go through an interface so commands can be checked without real tmux

## Phase 5: Completion
- Cobra ValidArgsFunction lists project names; `t-dev completion bash|zsh|fish`
- Install instructions in the README

## Phase 6: `t-dev project --config`
- Open the config in $EDITOR, create it with defaults on first run, validate after saving
- Add `--config get/set key value` for scripts

## Phase 7: Release
- GoReleaser binaries, `go install` path, install.sh, README docs, v0.1.0 tag
