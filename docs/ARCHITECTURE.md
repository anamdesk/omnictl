# omnictl architecture

omnictl is a single-binary CLI that logs into router admin pages over HTTP and runs a few network tasks. The code stays small on purpose: plain Go, standard library only, one binary, no hidden runtime.

## Request flow

```text
argv
  └─ cmd/omnictl/main.go
       ├─ help / --help / -h      -> printHelp()
       ├─ drivers                 -> printDrivers()
       ├─ version / --version / -v -> printVersion()
       └─ connect <target> <cmd> [args...]
            ├─ resolve target (huawei -> huawei-eg8041v5 alias)
            ├─ config.LoadEnv(envTarget, envPath)
            │    ├─ read OMNICTL_ENV or .env.local
            │    └─ prompt on stdin for missing user/pass
            ├─ pick driver by target name
            ├─ driver.Login()
            └─ dispatch: status | devices [--online] | blocked | block | unblock | unblock-all | restart
```

`main.go` owns argument parsing, target selection, help text, and error-to-exit-code handling. It does not parse router HTML or build endpoint-specific payloads. Those jobs live in the driver.

## Targets

Targets are versioned driver names, not generic vendor names. The current list lives in `availableDrivers` inside `cmd/omnictl/main.go`:

| Target | Model | Status | Env prefix |
| --- | --- | --- | --- |
| `huawei-eg8041v5` | Huawei EG8041V5 | supported | `HUAWEI_` |
| `tplink` | TP-Link | placeholder | `TPLINK_` |

`huawei` still works as an alias for `huawei-eg8041v5`, but the CLI prints a note telling the user to pick the explicit target. New docs and scripts should use `huawei-eg8041v5`.

Users can inspect this list at runtime:

```bash
./omnictl drivers
./omnictl help
```

## Packages

| Path | Job |
| --- | --- |
| `cmd/omnictl/main.go` | CLI entrypoint. Parses top-level args, prints help/drivers, loads config, picks a driver, calls `Login`, dispatches the command. |
| `cmd/omnictl/args.go` | Command argument parsers for `devices`, `block`, and `unblock`. |
| `cmd/omnictl/output.go` | Shared CLI table printers for devices and blocked entries. |
| `internal/config/env.go` | Reads colon-separated env files and falls back to interactive prompts. Also provides `RouterConfig`. |
| `internal/drivers/router.go` | Shared `Device` and `BlockedEntry` structs plus the `RouterInterface` every driver must satisfy. |
| `internal/drivers/huawei.go` | Huawei EG8041V5 driver: token login, cookie session, device list, restart. |
| `internal/drivers/huawei_filter.go` | Huawei LAN/WLAN filter parsing, blocked listing, per-device block/unblock, fresh-token refresh, and post-change verification. |
| `internal/drivers/tplink.go` | Placeholder driver. All methods return "TP-Link driver not implemented yet". |

## Driver contract

Every driver implements `RouterInterface`:

```go
type RouterInterface interface {
	Login() error
	GetStatus() error
	ListDevices(onlineOnly bool) ([]Device, error)
	ListBlocked() ([]BlockedEntry, error)
	BlockDevice(target string, force bool) error
	UnblockDevice(target string) error
	UnblockAll() error
	Restart(yes bool) error
}
```

Current CLI coverage:

| Method | Huawei EG8041V5 | Exposed by CLI? |
| --- | --- | --- |
| `Login` | Working | Always called before commands |
| `GetStatus` | Working | Yes: `status` |
| `ListDevices` | Working | Yes: `devices [--online]` (also used by `status`) |
| `ListBlocked` | Working | Yes: `blocked` |
| `UnblockAll` | Working | Yes: `unblock-all` |
| `Restart` | Working | Yes: `restart [--yes]` |
| `BlockDevice` | Working | Yes: `block <target> [--yes]` |
| `UnblockDevice` | Working | Yes: `unblock <target>` |

If you add a command to the CLI, update `printHelp` in `main.go` and the dispatch switch. If you add a method to the interface, update every driver or the build breaks. That is deliberate.

## Huawei driver notes

- Login flow: fetch `/asp/GetRandCount.asp` for a token, base64-encode the password, POST to `/login.cgi` with `x.X_HW_Token`, then keep the session cookie jar.
- Device list: POST to `/html/bbsp/common/GetLanUserDevInfo.asp`, unescape the router's `\x2e` / `\x3a` / `\x2d` / `\x20` sequences, then pull `new USERDevice(...)` rows with a regex.
- Blocking entries: `unblock-all` reads `/html/bbsp/macfilter/macfilter.asp` and the WLAN filter page, grabs a fresh `hwonttoken` before each delete, deletes each entry through the matching `del.cgi` endpoint, then refetches the page and fails if any entries remain.
- Per-device block: resolves target (MAC, IP, hostname, or alias) to a normalized MAC, adds a LAN entry and one WLAN entry per SSID via `add.cgi`, skips entries that already exist, and verifies all entries are present afterward. Unblock deletes only entries matching that MAC and verifies none remain. Both prompt for confirmation; `block --yes` skips its prompt.
- Blocked list: `blocked` reads the LAN and WLAN filter pages and reports each entry with network, SSID, MAC, and name; it is read-only.
- HTTP errors: `getRandToken`, `fetchHTML`, and `postForm` check for 2xx responses; login fails if no session cookie is stored; restart reports a failed `set.cgi` POST instead of claiming success.
- Timing: small sleeps between add/delete requests match how the router admin UI behaves. They are hardware calibration, not accidental padding.
- Redirect handling: the HTTP client uses `http.ErrUseLastResponse` so login redirects do not silently hide a failed auth.

The driver reads router HTML with regexes. That is brittle by nature, but the pages are old embedded admin UIs and a full HTML parser dependency is not worth it for a handful of pages.

## Adding another driver version

1. Add `internal/drivers/<model>.go` with a constructor like `NewVendorModelDriver(cfg config.RouterConfig)`.
2. Implement every method in `RouterInterface`. If a method is not ready, return a clear error instead of a fake success.
3. Add the target entry to `availableDrivers` in `cmd/omnictl/main.go` (target name, model, status, env prefix).
4. Add the matching case to the driver switch in `cmd/omnictl/main.go`.
5. Make sure `config.LoadEnv` can read that target's credential prefix. `LoadEnv` currently uppercases the name passed to it and appends `_`, so `huawei-eg8041v5` works through the temporary `huawei` env target. When a second Huawei model lands, map each target to its own prefix such as `HUAWEI_EG8041V5_` and `HUAWEI_HG8245_` instead of sharing `HUAWEI_`.
6. Add at least one test for the tricky part: login payload, response parsing, or target matching.

Keep parsing, HTTP transport, and command actions in separate helpers once the file starts pushing 300 lines. See `../AGENTS.md` for the exact modularity limits.

## Tests

`go test ./...` runs standard-library tests only:

- `internal/config/env_test.go`: prefixed keys, legacy Huawei keys, default URL, trailing-slash trim, vendor prefix isolation.
- `internal/drivers/huawei_test.go`: `httptest` coverage for login token/cookie handling, device parsing, filter delete + verification, and restart error paths.
- `internal/drivers/huawei_filter_test.go`: token extraction, filter row parsing, blocked list parsing, per-device block/unblock add/delete and verification.
- `cmd/omnictl/main_test.go`: argument parsing for `devices`, `block`, and `unblock`.

## Known gaps

- TP-Link driver is only a stub.
- `blocked` lists filter entries without reading the blacklist/whitelist policy mode; treat it as "blocked" only while the router is in blacklist mode.
- Huawei targets still share the `HUAWEI_` env prefix. Split it per target before adding a second Huawei model.
- No JSON output mode yet. Everything prints human-readable text.
- Credential parsing is simple `key:value` line splitting. Quotes, comments, and export syntax are not handled.
