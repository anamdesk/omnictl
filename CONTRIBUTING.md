# Contributing

Small project, simple workflow.

## Local setup

```bash
git clone https://github.com/anamdesk/omnictl.git
cd omnictl
go test ./...
go vet ./...
make build
```

Go 1.21 or newer is required. The project uses only the standard library, so there is no dependency install step.

## Making changes

1. Open an issue or describe the change first if it touches the CLI contract or a driver.
2. Keep changes focused. Don't mix a bugfix with a refactor nobody asked for.
3. Follow the rules in [AGENTS.md](AGENTS.md), especially the size limits and driver contract.
4. Add a small test when you add parsing, branching, or credential logic. There is no test suite yet, so one useful test is better than none.
5. Run `gofmt -w .`, `go test ./...`, `go vet ./...`, and `make build` before opening a PR.

## Secrets

Never commit `.env.local`, real router passwords, session cookies, or router backups. Use the placeholders in `README.md` in examples and tests.

## Pull requests

Keep the title short and imperative, for example:

```text
Add TP-Link login handshake
Fix Huawei token refresh on restart
```

Describe what changed, why, and how you checked it. If you tested against a real router, say which model and firmware version.

## Commit style

Short subject line. Body optional. Examples:

```text
Add unblock-all command
Fix env file fallback for custom path
```

No need for a heavy convention. Just keep one commit to one logical change.
