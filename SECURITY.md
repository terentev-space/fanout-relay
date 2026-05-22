# Security Policy

## Supported Versions

Fanout Relay is currently pre-1.0. Security fixes are expected to target the `master` branch until versioned releases are introduced.

## Reporting A Vulnerability

Please do not open public GitHub issues for security vulnerabilities.

Report security issues privately to the repository owner through GitHub:

https://github.com/terentev-space/fanout-relay/security/advisories/new

If GitHub private vulnerability reporting is not available, contact the maintainer through the profile associated with the repository.

## Scope

Security-sensitive areas include:

- Request validation bypasses.
- Incorrect client IP handling behind trusted proxies.
- Leakage of request bodies, headers, tokens, or webhook payloads.
- UI access control issues.
- Denial-of-service risks caused by body size limits, timeouts, or fan-out behavior.

## Operational Guidance

- Keep real `config.yml` files out of git.
- Use strong UI access keys.
- Put the UI behind a trusted network or reverse proxy in production.
- Configure `server.trusted_proxies` only for real trusted proxy ranges.
- Avoid `full` log mode for sensitive payloads unless strictly required.
