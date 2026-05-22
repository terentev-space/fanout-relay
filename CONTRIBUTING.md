# Contributing

Thanks for your interest in Fanout Relay.

## Development Setup

Requirements:

- Go 1.22 or newer.
- Docker and Docker Compose, if you want to test the container flow.

Prepare a local config:

```sh
cp config.example.yml config.yml
```

Run config validation:

```sh
go run ./cmd/proxy --config ./config.example.yml --check-config
```

Run tests:

```sh
go test ./...
```

Run the relay locally:

```sh
go run ./cmd/proxy --config ./config.yml
```

## Pull Requests

- Keep changes focused and easy to review.
- Add or update tests for behavioral changes.
- Update `README.md` or `config.example.yml` when config or user-facing behavior changes.
- Do not commit real `config.yml` files, secrets, tokens, webhook URLs, or private infrastructure details.

## Code Style

- Use `gofmt` for Go files.
- Prefer small, explicit helpers over broad abstractions.
- Keep request handling behavior predictable and covered by tests.
