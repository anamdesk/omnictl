# omnictl Agent Guide

This repo holds `omnictl`, a small Go CLI for managing routers from the terminal. It talks to router admin pages over HTTP, keeps credentials out of the source tree, and builds into one static binary with zero external dependencies. The rules below are written for any coding agent or model working on this project. Read this file before changing code.

## Code Modularity & Workflow Rules

### 0. Priority & Conflict Resolution
1. **Correctness, Security & Scope Guard:** Never break existing behavior, violate project security rules, or refactor unrelated code during small bugfixes.
2. **Hard Modularity Limits:** Prevent new or modified active files from exceeding 500 LOC regardless of other rules.
3. **Minimalism / YAGNI (e.g., Ponytail):** Write minimal code using Go's standard library and existing project patterns. Avoid premature abstractions unless required by modularity limits.
4. **Soft Modularity Targets:** Aim for 200–300 LOC per active code file.

### 1. Hard Rules (Mandatory)
- **Max File Size (500 LOC):** Active logic (`internal/**/*.go`), entrypoints (`cmd/omnictl/main.go`), and CLI/output files MUST NOT exceed 500 lines. Before adding new features to a file >= 500 lines, STOP and propose a split plan first. Current baseline has no files over 500 lines; `internal/drivers/huawei_filter.go` sits around 404 lines (above the soft target), so treat it as near the cap.
- **Thin Entrypoints & UI (Max 250 LOC):** Keep business logic, HTTP flows, and device parsing out of entrypoints/controllers (`cmd/omnictl/main.go`) and CLI output helpers (`cmd/omnictl/output.go`, `cmd/omnictl/args.go`). Extract core logic into `internal/config/`, `internal/drivers/`, or a new `internal/<job>/` package when it earns its own file. The entrypoint is currently around 233 LOC; keep it <= 250 LOC.
- **No Code Truncation:** NEVER output placeholders like `// ... existing code ...` or `# ... rest of logic ...` when rewriting files. Always provide complete, runnable code.
- **Scope Guard (Bugfix & Legacy Exception):** No existing legacy files exceed 500 LOC as of the Dec 2026 audit. If one appears later: when fixing a minor bug (< 15 lines changed) in an existing file > 500 LOC, fix the bug directly WITHOUT refactoring the whole file unless explicitly asked.
- **Standard Library Only:** Keep zero third-party Go modules unless the user explicitly approves one. Do not add a dependency for something `net/http`, `encoding/base64`, `encoding/json`, `regexp`, or the standard library already covers.
- **Stable Driver Contract:** Every vendor driver must satisfy `drivers.RouterInterface` in `internal/drivers/router.go`. Keep existing methods working for callers in `cmd/omnictl/main.go` unless the user asks to change the contract.
- **Secrets Stay Out of Git:** Never hardcode router credentials, print passwords, or commit `.env.local`. Read config through `internal/config/env.go` and respect `OMNICTL_ENV`.
- **Safe Destructive Commands:** Do not run `unblock-all`, `restart`, or any live router mutation against a real router unless the user explicitly asks for it. Read-only `status` checks are fine when a router is reachable.

### 2. Soft Rules (Default Guidelines)
- **Ideal Target (200–300 LOC):** Keep active logic and CLI files within 200–300 lines. Split a growing driver by job: transport/session setup, page parsing, and per-command operations.
- **Structural Trigger:** Split a file if it contains > 4 distinct exported functions/methods or > 3 nested CLI output/parsing concerns, even if it is still under 300 lines.
- **Function Size (Max 50 LOC):** Extract new or heavily edited functions or methods exceeding 50 lines into descriptive private helpers. If you touch a long existing method such as `ListDevices` or `UnblockAll`, split only the part your change needs and leave unrelated behavior alone.
- **Exempt Files:** Line limits DO NOT apply to declarative/data files: `go.mod`, `go.sum`, `Makefile`, markdown docs (`README.md`, `AGENTS.md`, `docs/**/*.md`), `.gitignore`, `.env.local`, generated binaries, and test files (`*_test.go`).
- **Soft Limit Warning:** If an edit pushes an active logic file past 300 lines, append a 1-line note at the end of your response suggesting how to split it later.

### 3. Escape Hatches (Contextual Exceptions)
- **Prototype / Spike Mode:** If the user explicitly mentions "prototype", "spike", "experiment", or writes throwaway scripts under `scripts/` or `tmp/`, suspend LOC file-splitting limits until the user asks to refactor for production.
- **Sequential Algorithm / Parser Exemption:** Pure mathematical algorithms, state machines, or sequential parsers may exceed 500 LOC only if splitting harms linear readability, provided the agent states a 1-line justification. Router HTML/ASP response parsing is covered here, but the HTTP calls around it should still be extracted when practical.
- **Explicit Architecture Override:** If the repo defines explicit architecture contracts (`docs/ARCHITECTURE.md`, `internal/drivers/router.go`), follow those contracts strictly even if YAGNI suggests simplifying them.
- **Hardware Calibration Exception:** Router quirks such as endpoint paths, token names, and short waits between form posts are device behavior, not bloat. Do not remove them just to make code shorter; move them behind named constants or helpers instead.

### 4. Execution Protocol
- **Verify Line Count:** Check actual line counts using terminal commands (e.g., `wc -l`) rather than estimating.
- **Plan Multi-File Changes:** If a task requires creating or modifying > 3 files, output a brief file tree plan and wait for confirmation before writing code.
- **Post-Split Cleanup & Verification:** Remove unused imports, avoid circular dependencies, and verify with:
  ```bash
  cd omnictl
  go test ./...
  go vet ./...
  make build
  ```
- **Smoke Test Read-Only Path:** To check a real Huawei router without changing it:
  ```bash
  OMNICTL_ENV=/path/to/.env.local ./omnictl connect huawei-eg8041v5 status
  ```
- **Tests:** Tests exist for env parsing and Huawei driver logic. When you add non-trivial branching, parsing, or credential logic, add one small table-driven test or `httptest` test that fails if the behavior breaks. Use only the standard library's `testing` package and friends.

## Project Overview

`omnictl` lets you run commands like:

```bash
omnictl drivers
omnictl help
./omnictl connect huawei-eg8041v5 status
./omnictl connect huawei-eg8041v5 unblock-all
./omnictl connect huawei-eg8041v5 restart --yes
```

The CLI shape is `omnictl connect <target> <command> [args...]`. Targets are versioned driver names such as `huawei-eg8041v5`. The old `huawei` name still works as an alias for `huawei-eg8041v5`, but it prints a note asking for the explicit target. TP-Link is a stub, so treat it as a placeholder, not a finished driver.

## Architecture Map

```text
omnictl/
├── cmd/omnictl/main.go        # Top-level CLI dispatch, help, version, config load
├── cmd/omnictl/args.go        # Command argument parsers
├── cmd/omnictl/output.go      # CLI table output helpers
├── internal/config/env.go    # .env.local parser + interactive credential fallback
├── internal/drivers/router.go  # Device/BlockedEntry structs + RouterInterface contract
├── internal/drivers/huawei.go  # Huawei login/session, device list, restart
├── internal/drivers/huawei_filter.go  # Huawei LAN/WLAN filter list, block, unblock, verification
├── internal/drivers/tplink.go  # TP-Link placeholder; every method returns "not implemented yet"
├── docs/ARCHITECTURE.md      # Design notes, flow, and how to add a driver
├── docs/RELEASING.md         # Tag, changelog, and release workflow notes
├── CHANGELOG.md              # Version history
├── .github/workflows/ci.yml  # Format, vet, test, build on pushes and PRs
├── .github/workflows/release.yml  # Tag-triggered cross-platform release archives
├── Makefile                  # build / test / fmt / clean targets
├── go.mod                    # module github.com/anamdesk/omnictl, Go 1.21
├── README.md                 # User guide
├── AGENTS.md                 # Agent rules (all models)
└── CLAUDE.md                 # Claude entrypoint: imports @AGENTS.md
```

Request flow in one line: `main.go` handles `help`, `drivers`, and `version` early; otherwise it loads config from `.env.local` or stdin, resolves the versioned target name, calls `Login()`, then dispatches the requested command through `RouterInterface`.

## Commands & Recipes

```bash
cd omnictl

make build                                   # build stripped binary ./omnictl
make build VERSION=v0.1.0                    # inject version string
go build -o omnictl ./cmd/omnictl            # plain build
go test ./...                                # run unit tests
go vet ./...                                 # static checks
make clean                                   # remove ./omnictl
```

Run the CLI from `omnictl`:

```bash
./omnictl drivers
./omnictl help
./omnictl connect huawei-eg8041v5 status
./omnictl connect huawei-eg8041v5 unblock-all
./omnictl connect huawei-eg8041v5 restart          # asks for confirmation
./omnictl connect huawei-eg8041v5 restart --yes    # skips confirmation
```

Config lookup order:

1. `OMNICTL_ENV` points to a custom env file.
2. Otherwise `.env.local` in the current working directory.
3. Missing values get prompted interactively.

`.env.local` uses colon-separated lines, not `=`:

```text
HUAWEI_USER:admin
HUAWEI_PASS:secret
HUAWEI_URL:http://192.168.18.1
```

The Huawei fallback also accepts the legacy `user:`, `pass:`, and `url:` keys. `README.md` has the user-facing version of this setup.

## Security Rules

- Treat `.env.local`, router backups, and any credentials as secrets. They stay untracked and out of docs/examples.
- Do not add commands that dump or log session cookies, tokens, or passwords.
- Keep HTTP timeouts on new clients. Do not use `http.DefaultClient` with no timeout.
- The router admin pages use plain HTTP on the local LAN. Do not blast credentials to arbitrary hosts; `HUAWEI_URL` comes from trusted local config.
- Prefer read-only checks first. Ask before live `restart`, `unblock-all`, or future `block`/`unblock` runs.

## Git Workflow

- The git repository lives inside `omnictl/`. Run git commands from there unless the user says otherwise.
- Keep commits small and tied to one change. Do not commit the built `omnictl` binary or `.env.local`.
- Do not rewrite or amend the user's history unless asked. Do not force-push.
- If a change touches more than three files, share the file plan first as noted in the Execution Protocol.
