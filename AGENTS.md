# AGENTS.md

## What this repo is

MyGoNVim is a Neovim GUI for macOS and Windows. It uses MyGo native UI.
The code is Go only. It uses no cgo and no web view.
Windows and macOS are the targets. Linux works for development.

## Build and test

- Run `go vet ./... && go test ./...` before you propose a change.
- Run `go tool mygo vet .` to check UI element lifetimes.
- Set `NVIM_BIN` to a real Neovim binary to run the real `nvim --embed` tests.
- MyGo is pinned to v1.0.0-beta.4 in `go.mod`. Do not change the pin without approval.
- CI and release packages use the `mygo_nowebview` tag. Keep `CGO_ENABLED=0` for cross builds.

## Layout

- `internal/grid`: screen model from `redraw` events.
- `internal/input`: keys and IME to `nvim_input` notation.
- `internal/nvimproc`: find, start and talk to nvim.
- `internal/appmenu`: the menu bar.
- `internal/openfiles`: paths to the Ex command that opens them.
- `internal/fontcfg`: font selection and `guifont` parsing.
- `internal/gui`: the MyGo view that draws the grid.

## Rules

- Do not add model attribution trailers to commit messages.
- Do not claim hardware verification from CI results. CI does not verify native menus, real input methods, gestures, or packaged apps on physical macOS or Windows machines. State what CI proved and what it did not prove.
- A release starts only from a `v*` tag that matches the version in `mygo.json`. Do not push a tag without approval.
- Keep README translations in sync: `README.md` (English), `README.ja.md`, `README.zh-CN.md`.
