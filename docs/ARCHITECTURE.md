# omnictl architecture

omnictl is a single-binary CLI that logs into router admin pages over HTTP and runs a few network tasks. The code stays small on purpose: plain Go, standard library only, one binary, no hidden runtime.

## Request flow

```text
argv
  └─ cmd/netctl/main.go
       ├─ parse: connect <vendor> <command> [args...]
       ├─ config.LoadEnv(vendor, envPath)
       │    ├─ read OMNICTL_ENV or .env.local
       │    └─ prompt on stdin for missing user/pass
       ├─ pick driver by vendor name
       ├─ driver.Login()
       └─ dispatch: status | unblock-all | restart
```

`main.go` owns argument parsing, vendor selection, and error-to-exit-code handling. It does not parse router HTML or build endpoint-specific payloads. Those jobs live in the driver.

## Packages

| Path | Job |
| --- | --- |
| `cmd/netctl/main.go` | CLI entrypoint. Parses args, loads config, picks a driver, calls `Login`, dispatches the command. |
| `internal/config/env.go` | Reads colon-separated env files and falls back to interactive prompts. Also provides `RouterConfig`. |
| `internal/drivers/router.go` | Shared `Device` struct and the `RouterInterface` every vendor driver must satisfy. |
| `internal/drivers/huawei.go` | Huawei EG8041V5 driver: token login, cookie session, device list, LAN/WLAN unblock-all, restart. |
| `internal/drivers/tplink.go` | Placeholder driver. All methods return "TP-Link driver not implemented yet". |

## Driver contract

Every vendor driver implements `RouterInterface`:

```go
type RouterInterface interface {
	Login() error
	GetStatus() error
	ListDevices(onlineOnly bool) ([]Device, error)
	BlockDevice(target string, force bool) error
	UnblockDevice(target string) error
	UnblockAll() error
	Restart(yes bool) error
}
```

Current CLI coverage:

| Method | Huawei | Exposed by CLI? |
| --- | --- | --- |
| `Login` | Working | Always called before commands |
| `GetStatus` | Working | Yes: `status` |
| `ListDevices` | Working | Used by `status` |
| `UnblockAll` | Working | Yes: `unblock-all` |
| `Restart` | Working | Yes: `restart [--yes]` |
| `BlockDevice` | Not ported yet | No |
| `UnblockDevice` | Not ported yet | No |

If you add a command to the CLI, update `printHelp` in `main.go` and the dispatch switch. If you add a method to the interface, update every driver or the build breaks. That is deliberate.

## Huawei driver notes

- Login flow: fetch `/asp/GetRandCount.asp` for a token, base64-encode the password, POST to `/login.cgi` with `x.X_HW_Token`, then keep the session cookie jar.
- Device list: POST to `/html/bbsp/common/GetLanUserDevInfo.asp`, unescape the router's `\x2e` / `\x3a` / `\x2d` / `\x20` sequences, then pull `new USERDevice(...)` rows with a regex.
- Blocking entries: `unblock-all` reads `/html/bbsp/macfilter/macfilter.asp` and the WLAN filter page, grabs a fresh `hwonttoken`, then deletes each entry through the matching `del.cgi` endpoint.
- Timing: small sleeps between delete requests match how the router admin UI behaves. They are hardware calibration, not accidental padding.
- Redirect handling: the HTTP client uses `http.ErrUseLastResponse` so login redirects do not silently hide a failed auth.

The driver reads router HTML with regexes. That is brittle by nature, but the pages are old embedded admin UIs and a full HTML parser dependency is not worth it for a handful of pages.

## Adding another vendor

1. Add `internal/drivers/<vendor>.go` with a constructor like `NewVendorDriver(cfg config.RouterConfig)`.
2. Implement every method in `RouterInterface`. If a method is not ready, return a clear error instead of a fake success.
3. Add the vendor case to the switch in `cmd/netctl/main.go`.
4. Update the vendor list in `printHelp`.
5. Add the credential prefix to the docs. `config.LoadEnv` looks for `<VENDOR>_USER`, `<VENDOR>_PASS`, and `<VENDOR>_URL` (uppercase vendor name plus underscore).
6. Add at least one test for the tricky part: login payload, response parsing, or target matching.

Keep parsing, HTTP transport, and command actions in separate helpers once the file starts pushing 300 lines. See `../AGENTS.md` for the exact modularity limits.

## Known gaps

- No automated tests yet.
- `block` and `unblock` are in the interface but not ported to the Huawei driver or CLI.
- TP-Link driver is only a stub.
- No JSON output mode yet. Everything prints human-readable text.
- Credential parsing is simple `key:value` line splitting. Quotes, comments, and export syntax are not handled.
