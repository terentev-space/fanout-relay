# Fanout Relay

[![CI](https://github.com/terentev-space/fanout-relay/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/terentev-space/fanout-relay/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

English | [Русский](README.ru.md)

Fanout Relay is a self-hosted HTTP relay for webhook and callback workflows. It accepts an incoming HTTP request, matches it against a configured route, validates path arguments, headers, query parameters, and client IPs, then forwards the request body and method to one or more target endpoints.

It is not a byte-for-byte reverse proxy. Fanout Relay focuses on controlled webhook fan-out, request validation, lightweight request rewriting, and predictable response policies.

## Features

- Route matching with required and optional path arguments.
- Method, IP, path argument, header, and query parameter validation.
- Fan-out forwarding to multiple HTTP targets.
- Request body forwarding with configurable size limits.
- Header, query, and path argument modification rules.
- Template variables for target URLs, headers, queries, and log URLs.
- Response modes for first-success, all-success, always-200, and aggregate behavior.
- Optional browser UI for route inspection, request testing, and live request history.
- Docker, Docker Compose, and systemd friendly deployment.

## Use Cases

- Send one external webhook to multiple internal services.
- Validate webhook shape before it reaches private backends.
- Normalize path arguments, headers, or query parameters before forwarding.
- Preserve the original client IP through `X-Forwarded-For` and `X-Real-IP`.
- Return a stable response policy to providers with strict retry behavior.
- Log success and failure events to external endpoints.

## Repository

The public repository is:

```text
https://github.com/terentev-space/fanout-relay
```

The default branch is `master`.

Clone it with:

```sh
git clone https://github.com/terentev-space/fanout-relay.git
cd fanout-relay
```

## Requirements

- Go 1.22 or newer.
- Network access for downloading Go modules.
- Optional: Docker and Docker Compose.

## Quick Start

Create a local config from the example:

```sh
cp config.example.yml config.yml
```

Validate the config:

```sh
go run ./cmd/proxy --config ./config.yml --check-config
```

Expected output:

```text
config ok
```

Run the relay:

```sh
go run ./cmd/proxy --config ./config.yml
```

By default, the example config listens on `:8080`.

## Build

Build a local binary:

```sh
go build -o fanout-relay ./cmd/proxy
./fanout-relay --config ./config.yml
```

Print the application version:

```sh
./fanout-relay --version
```

The version output also includes the build year, author, and project URL. Release builds embed the tag version and build year at compile time.

## Release

Release binaries are built by the GitHub Actions `Release` workflow. It runs when a version tag in the `vX.Y.Z` format is pushed, for example `v0.1.0`.

Before releasing:

```sh
go test ./...
```

Update `CHANGELOG.md`, commit the changes, and push them to `master`:

```sh
git add CHANGELOG.md
git commit -m "Prepare v0.1.0 release"
git push origin master
```

Create and push an annotated tag:

```sh
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

After the tag is pushed, GitHub Actions builds archives for Linux, macOS, and Windows, creates `SHA256SUMS`, and publishes a GitHub Release. The binary version is taken from the tag name, the build year is embedded at compile time, and both are available through:

```sh
./fanout-relay --version
```

## Docker Compose

Create `config.yml` first:

```sh
cp config.example.yml config.yml
```

Start the service:

```sh
docker compose up --build
```

The included `docker-compose.yml` mounts the local config as `/app/config.yml`:

```yaml
services:
  fanout-relay:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./config.yml:/app/config.yml:ro
    command: ["--config", "/app/config.yml"]
    restart: unless-stopped
```

Validate the mounted config inside the container:

```sh
docker compose run --rm fanout-relay --config /app/config.yml --check-config
```

## Systemd Deployment

For production on Ubuntu or Debian, place the binary and config under stable paths and run the relay as a dedicated service user.

Build the binary:

```sh
go build -o fanout-relay ./cmd/proxy
```

Install files:

```sh
sudo useradd --system --no-create-home --shell /usr/sbin/nologin fanout-relay
sudo install -m 0755 fanout-relay /usr/local/bin/fanout-relay
sudo install -d -m 0750 -o fanout-relay -g fanout-relay /etc/fanout-relay
sudo install -m 0640 -o fanout-relay -g fanout-relay config.example.yml /etc/fanout-relay/config.yml
```

Create `/etc/systemd/system/fanout-relay.service`:

```ini
[Unit]
Description=Fanout Relay
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=fanout-relay
Group=fanout-relay
ExecStart=/usr/local/bin/fanout-relay --config /etc/fanout-relay/config.yml
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/etc/fanout-relay

[Install]
WantedBy=multi-user.target
```

Validate and start:

```sh
sudo -u fanout-relay /usr/local/bin/fanout-relay --config /etc/fanout-relay/config.yml --check-config
sudo systemctl daemon-reload
sudo systemctl enable --now fanout-relay
sudo systemctl status fanout-relay
```

If the relay needs to receive public traffic on ports `80` or `443`, put Nginx, Caddy, or another reverse proxy in front of it and keep `server.listen` on an unprivileged port such as `:8080`.

## CLI

```text
Usage of fanout-relay:
  --config string
        path to config.yml (default "./config.yml")
  --check-config
        load and validate config, then exit
  --version
        print version and exit
```

## Configuration

Fanout Relay uses YAML configuration. Start with `config.example.yml` and keep your real `config.yml` out of git.

Top-level sections:

- `server`: listener, timeouts, body size limit, and trusted proxies.
- `ui`: optional browser UI settings.
- `routes`: route matching, validation, modification, response policy, and targets.

Minimal shape:

```yaml
server:
  listen: ":8080"
  read_header_timeout_seconds: 10
  request_timeout_seconds: 30
  max_body_size_mb: 10
  trusted_proxies:
    - "127.0.0.1/32"

ui:
  enabled: false
  path: "/_ui/"
  access_key: ""

routes:
  - name: "service1"
    enabled: true
    path: "/webhooks/service1/{arg0}/{arg1?}"
    methods: ["POST"]
    defaults:
      args:
        arg1: ""
    response:
      mode: "first_success"
      success_status: 200
      fail_status: 502
    validations:
      args:
        arg0:
          type: "string"
          required: true
          min_length: 2
          max_length: 64
          regex: "^[a-zA-Z0-9_-]+$"
      ips:
        mode: "off"
        values: []
      headers: []
      queries: []
    modify:
      args: []
      headers: []
      queries: []
    targets:
      - name: "backend"
        url: "https://backend.example.com/{arg0}/{arg1}"
        timeout_seconds: 10
        logs:
          success:
            url: ""
            mode: "off"
          fail:
            url: ""
            mode: "off"
```

## Request Flow

For every incoming request:

1. A `request_id` is generated.
2. The body is read as raw bytes with the `server.max_body_size_mb` limit.
3. The client IP is resolved using `server.trusted_proxies`.
4. The request path is matched against enabled routes.
5. Path arguments are extracted and defaults are applied.
6. Method, IP, argument, header, and query validations run.
7. Modification rules are applied.
8. Target URLs are rendered.
9. The request is forwarded to each configured target.
10. Target results are logged to stdout and optional log endpoints.
11. The client receives a response according to `route.response.mode`.

If validation fails, the request is not forwarded and the client receives a JSON error response.

## Routes And Path Args

Routes use simple path patterns:

```text
/webhooks/service1/{arg0}/{arg1?}
```

Supported segment types:

- Static segment: `/webhooks`
- Required argument: `{arg0}`
- Optional argument: `{arg1?}`

Optional path arguments should have defaults under `routes[].defaults.args`.

## Validation

Validation rules can be applied to path arguments, headers, and query parameters.

Supported fields:

- `type`: `string`, `int`, `float`, or `bool`.
- `required`: whether the value must be present.
- `default`: fallback value for optional values.
- `allowed`: exact allow-list.
- `regex`: regular expression that must match.
- `equals`: exact required value.
- `contains`: required substring.
- `min` and `max`: numeric bounds.
- `min_length` and `max_length`: string length bounds.

IP validation supports:

- `off`: do not validate client IP.
- `allow`: accept only listed CIDRs or IPs.
- `deny`: reject listed CIDRs or IPs.

## Modification Rules

Modification rules can be applied to path arguments, headers, and query parameters.

Supported actions:

- `set`: set a value.
- `remove`: remove a value.
- `lowercase`: convert a value to lowercase.
- `uppercase`: convert a value to uppercase.
- `replace`: replace `old` with `new`.

Example:

```yaml
modify:
  headers:
    - name: "X-Original-Remote-Addr"
      action: "set"
      value: "{{client.ip}}"
  queries:
    - name: "proxied"
      action: "set"
      value: "1"
```

## Template Variables

Templates use simple string replacement. They do not execute code, conditions, loops, or functions.

Common variables:

- `{{request.id}}`
- `{{request.method}}`
- `{{request.path}}`
- `{{request.raw_query}}`
- `{{client.ip}}`
- `{{route.name}}`
- `{{target.name}}`
- `{{arg.<name>}}`, for example `{{arg.arg0}}`
- `{{query.<name>}}`
- `{{header.<name>}}`

Legacy path placeholders such as `{arg0}` are also supported in target URLs.

## Targets

Each route can forward to one or more targets:

```yaml
targets:
  - name: "backend-1"
    url: "https://backend-1.example.com/{arg0}/{arg1}"
    timeout_seconds: 10
    logs:
      success:
        url: "https://log.example.com/success"
        mode: "message_url"
      fail:
        url: "https://log.example.com/fail"
        mode: "full"
```

Target log modes:

- `off`: do not send external logs.
- `message`: send a compact JSON message.
- `message_url`: include the rendered target URL.
- `full`: include request and response details. Use carefully with sensitive payloads.

## Response Modes

- `first_success`: return the first successful target response, otherwise return `fail_status`.
- `all_success`: return success only if all targets succeed.
- `always_200`: always return `success_status`; useful for webhook providers where retries are not desired.
- `aggregate`: return a JSON summary of all target results.

## UI Panel

The optional UI can be enabled in config:

```yaml
ui:
  enabled: true
  path: "/_ui/"
  access_key: "change-me"
```

When enabled, open:

```text
http://localhost:8080/_ui/
```

The UI provides:

- Active route overview.
- Test request form.
- Dry-run previews.
- Generated `curl` commands.
- Live request history.

Use a strong `access_key` and put the UI behind a trusted network or reverse proxy in production.

## Source IP Handling

Fanout Relay uses `server.trusted_proxies` to decide when forwarded IP headers are trusted.

It can add or update:

- `X-Forwarded-For`
- `X-Real-IP`
- Optional custom headers through modification rules.

The relay does not preserve the original TCP source IP when forwarding, because outgoing requests are new HTTP client requests.

## Error Responses

Errors are returned as JSON:

```json
{
  "error": "route_not_found",
  "request_id": "..."
}
```

Common error codes include:

- `route_not_found`
- `method_not_allowed`
- `validation_failed`
- `body_too_large`
- `target_failed`
- `request_timeout`

## Testing

Run all tests:

```sh
go test ./...
```

Run tests with race detection:

```sh
go test -race ./...
```

Run config validation:

```sh
go run ./cmd/proxy --config ./config.example.yml --check-config
```

## Production Notes

- Keep real `config.yml` files outside git.
- Validate config with `--check-config` before deployment.
- Set strict `server.max_body_size_mb` limits.
- Configure `server.trusted_proxies` only for real trusted proxy or load balancer ranges.
- Use `ips.mode: "allow"` for providers with known IP ranges.
- Avoid `full` log mode for sensitive payloads unless strictly needed.
- Use short target timeouts when webhook clients should not wait for slow backends.
- Collect stdout logs through Docker logs, systemd journal, or your logging agent.

## Security

Please report security issues privately. See [SECURITY.md](SECURITY.md).

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Third-Party Notices

Third-party dependency license information is available in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## License

Fanout Relay is licensed under the [MIT License](LICENSE).
