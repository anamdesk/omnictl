# Security Policy

omnictl talks to local router admin pages over plain HTTP and stores credentials in a local env file. Keep that in mind when reporting or sharing issues.

## Report a vulnerability

Use GitHub's private vulnerability reporting on this repository if available, or open an issue that describes the problem without secrets, router addresses, cookies, or screenshots of real credentials.

Please don't paste:

- `.env.local` contents
- real router passwords or session tokens
- public IPs or router backups
- screenshots that show admin credentials

## Scope

In scope:

- credential leaks into logs or git history
- command injection or path traversal in the CLI
- unsafe handling of `.env.local`
- destructive router commands that run without user intent

Out of scope:

- vulnerabilities in the router firmware itself
- issues that require access to a router you don't own
- the plain HTTP nature of the local router admin UI

## Supported versions

Only the latest `main` branch is supported right now.
