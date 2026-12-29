# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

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

[Unreleased]: https://github.com/anamdesk/omnictl/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/anamdesk/omnictl/releases/tag/v0.1.0
