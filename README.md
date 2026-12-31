# omnictl

A tiny Go CLI for poking at your router from the terminal. Right now it speaks Huawei EG8041V5 web admin pages, and the driver layout leaves room for other vendors later. It uses only the Go standard library, so the build has zero external dependencies and produces one static binary you can copy to macOS, Linux, or Windows.

## What it can do

- List devices connected to the router, with IP, MAC, port, and online status.
- Block a device across LAN and WLAN MAC filters, or unblock it again.
- Show current blocked LAN/WLAN filter entries with `blocked`.
- Clear all LAN and WLAN MAC filter entries with `unblock-all`.
- Reboot the router without wiping its config.
- Load credentials from a local env file, or ask for them when something is missing.
- Pick a versioned driver target with `connect <target>`, so new router models can plug in without changing the command shape.
- Show built-in usage with `omnictl help` and the available targets with `omnictl drivers`.

The TP-Link driver is stubbed out for now. The CLI rejects it with a not-implemented message rather than pretending to work.

## Install and build

You need Go 1.21 or newer.

Install straight from the module path:

```bash
go install github.com/anamdesk/omnictl/cmd/omnictl@latest
```

Or build from source:

```bash
cd omnictl
make build
```

That writes `./omnictl`. A plain `go build` works too:

```bash
go build -o omnictl ./cmd/omnictl
```

Check the version:

```bash
./omnictl version
```

Release builds inject the tag, so `make build VERSION=v0.1.0` prints `omnictl v0.1.0`. Prebuilt archives are attached to GitHub Releases.

Want a binary for another OS? Go cross-compiles without extra tools:

```bash
GOOS=windows GOARCH=amd64 go build -o omnictl.exe ./cmd/omnictl
GOOS=linux   GOARCH=amd64 go build -o omnictl     ./cmd/omnictl
```

## Configuration

Put router credentials in `.env.local` in the directory where you run the command. Use `key:value` lines:

```text
HUAWEI_USER:admin
HUAWEI_PASS:secret
HUAWEI_URL:http://192.168.18.1
```

For Huawei, the older `user:`, `pass:`, and `url:` keys also work. The URL defaults to `http://192.168.18.1` when unset.

Need a different env file? Point `OMNICTL_ENV` at it:

```bash
OMNICTL_ENV=/path/to/.env.local ./omnictl connect huawei-eg8041v5 status
```

If `user` or `pass` is still empty, omnictl prompts for the missing value on stdin.

Keep `.env.local` out of git. The repo's `.gitignore` already ignores it.

## Usage

```bash
./omnictl drivers
./omnictl help
./omnictl version
./omnictl connect huawei-eg8041v5 status
./omnictl connect huawei-eg8041v5 devices
./omnictl connect huawei-eg8041v5 devices --online
./omnictl connect huawei-eg8041v5 blocked
./omnictl connect huawei-eg8041v5 block 192.168.18.65 --yes
./omnictl connect huawei-eg8041v5 unblock 192.168.18.65
./omnictl connect huawei-eg8041v5 unblock-all
./omnictl connect huawei-eg8041v5 restart        # asks for confirmation
./omnictl connect huawei-eg8041v5 restart --yes  # skips the prompt
```

The command shape is:

```text
omnictl connect <target> <command> [args...]
```

Check what can run right now:

```bash
./omnictl drivers
```

Targets listed:

| Target | Model | Status | Env prefix |
| --- | --- | --- | --- |
| `huawei-eg8041v5` | Huawei EG8041V5 | supported | `HUAWEI_` |
| `tplink` | TP-Link | placeholder | `TPLINK_` |

The old `huawei` name still works as an alias for `huawei-eg8041v5`, but the CLI prints a note telling you to use the explicit target. Good enough for old scripts; noisy enough that new scripts pick the clear name.

Available commands for `huawei-eg8041v5`:

| Command | What it does |
| --- | --- |
| `status` | Logs in and prints the connected device table. |
| `devices` | Lists connected devices; add `--online` to show online devices only. |
| `blocked` | Lists blocked LAN/WLAN MAC filter entries with MAC, SSID, and name. |
| `block` | Adds LAN and WLAN MAC filter entries for a device. Target can be MAC, IP, hostname, or alias; add `--yes` to skip the prompt. |
| `unblock` | Removes matching LAN and WLAN MAC filter entries for a device. Target can be MAC, IP, hostname, or alias. |
| `unblock-all` | Removes every LAN and WLAN MAC filter entry. |
| `restart` | Sends a reboot command. Add `--yes` to skip the prompt. |

`status`, `devices`, and `blocked` are read-only. `block`, `unblock`, `unblock-all`, and `restart` change the router, so use them on purpose.

## Project layout

```text
cmd/omnictl/main.go            CLI entrypoint and command dispatch
cmd/omnictl/args.go            Command argument parsers
cmd/omnictl/output.go          CLI table output helpers
internal/config/env.go         .env.local loader and interactive prompt fallback
internal/drivers/router.go     Device, BlockedEntry, and RouterInterface contract
internal/drivers/huawei.go     Huawei EG8041V5 driver: login, devices, restart
internal/drivers/huawei_filter.go  Huawei LAN/WLAN filter list, block, unblock, and verification
internal/drivers/tplink.go     TP-Link placeholder driver
docs/ARCHITECTURE.md           Design notes and how to add a driver
docs/RELEASING.md              Versioning and release process
CHANGELOG.md                   Version history
AGENTS.md                      Rules for coding agents working in this repo
CLAUDE.md                      Pointer to AGENTS.md for Claude-based agents
Makefile                       build, test, fmt, and clean targets
```

## Development

```bash
go test ./...
go vet ./...
make build
```

Tests cover env parsing, CLI argument parsing, Huawei page parsing, login, device listing, blocked listing, per-device block/unblock, filter clearing, and restart error handling. If you add parsing or branching logic, add one small test that fails when the logic breaks.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the request flow, driver contract, and the steps for adding another router vendor. If you're an AI agent, read [AGENTS.md](AGENTS.md) first.

## Contributing and license

Pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening one. For security issues, check [SECURITY.md](SECURITY.md).

MIT licensed. See [LICENSE](LICENSE).
