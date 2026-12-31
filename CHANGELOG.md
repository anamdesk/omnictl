# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.4.1] - 2026-12-31

### Changed

- Updated README, architecture docs, and AGENTS map for `devices`, `blocked`, `block`, and `unblock`, the new CLI helper files, and test coverage.
- Documented that `blocked` lists filter entries without checking blacklist/whitelist mode.

## [0.4.0] - 2026-12-31

### Added

- `blocked` command for the Huawei EG8041V5 driver to list blocked LAN/WLAN MAC filter entries with network, SSID, MAC, and name.
- Unit test for parsing blocked LAN and WLAN entries.

## [0.3.1] - 2026-12-31

### Fixed

- Refetch the filter list and token before each delete so renumbered entries stay valid, bound retries, and verify no matching entries remain.

## [0.3.0] - 2026-12-31

### Added

- `block <target> [--yes]` and `unblock <target>` commands for the Huawei EG8041V5 driver.
- Device targets can be matched by MAC, IP, hostname, or alias.
- Blocking adds verified LAN and per-SSID WLAN MAC filter entries and skips duplicates; unblocking deletes only the matching MAC.
- Unit tests for per-device block/unblock flows and their argument parsing.

## [0.2.0] - 2026-12-31

### Added

- `devices` command for the Huawei EG8041V5 driver to list connected devices, with `--online` to show online devices only.
- Unit tests for `devices` argument parsing.

## [0.1.1] - 2026-12-29

### Fixed

- Validate target names before loading config, so `tplink` and unknown targets fail fast without prompting for credentials.
- Check HTTP status codes on Huawei token, page fetch, and form POST calls.
- Report restart failures when the token is missing or the reboot POST fails, instead of printing success.
- Trim trailing slashes from configured router URLs.
- Verify LAN/WLAN filter entries are actually gone after `unblock-all` and refetch a fresh token before each delete.
- Simplify login cookie detection to fail whenever no session cookie was set.

### Changed

- Split Huawei filter logic into `internal/drivers/huawei_filter.go`.
- Added unit tests for env parsing, filter parsing, login, device listing, filter clearing, and restart error handling.

## [0.1.0] - 2026-12-29

### Added

- `omnictl` CLI with `connect <target> <command>`.
- Huawei EG8041V5 driver: token login, device list, `unblock-all`, and `restart`.
- TP-Link placeholder driver.
- `help`, `drivers`, and `version` commands.
- Credential loading from `.env.local` or prompts for missing values.
- `OMNICTL_ENV` support for custom env file paths.
- GitHub Actions CI and release workflows.
- Cross-platform release archives for macOS, Linux, and Windows (amd64 and arm64).

[Unreleased]: https://github.com/anamdesk/omnictl/compare/v0.4.1...HEAD
[0.4.1]: https://github.com/anamdesk/omnictl/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/anamdesk/omnictl/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/anamdesk/omnictl/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/anamdesk/omnictl/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/anamdesk/omnictl/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/anamdesk/omnictl/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/anamdesk/omnictl/releases/tag/v0.1.0
