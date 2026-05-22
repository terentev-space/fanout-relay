# Fanout Relay

[![CI](https://github.com/terentev-space/fanout-relay/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/terentev-space/fanout-relay/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | Русский

Fanout Relay - self-hosted HTTP relay для webhook и callback сценариев. Он принимает входящий HTTP-запрос, сопоставляет его с настроенным route, валидирует path args, headers, query params и client IP, затем пересылает body и method запроса в один или несколько target endpoints.

Это не byte-to-byte reverse proxy. Fanout Relay сфокусирован на контролируемом fan-out для webhook, валидации запросов, легком изменении запроса и предсказуемых response policies.

## Возможности

- Route matching с обязательными и optional path args.
- Валидация method, IP, path args, headers и query params.
- Fan-out forwarding в несколько HTTP targets.
- Пересылка request body с настраиваемым лимитом размера.
- Правила изменения headers, queries и path args.
- Template variables для target URLs, headers, queries и log URLs.
- Response modes: first-success, all-success, always-200 и aggregate.
- Optional browser UI для просмотра routes, тестовых запросов и live request history.
- Удобный деплой через Docker, Docker Compose и systemd.

## Сценарии Использования

- Отправить один внешний webhook в несколько внутренних сервисов.
- Проверить форму webhook до того, как он попадет во внутренние backends.
- Нормализовать path args, headers или query params перед forwarding.
- Передать исходный client IP через `X-Forwarded-For` и `X-Real-IP`.
- Вернуть стабильный response provider-ам со строгим retry behavior.
- Логировать success и failure events во внешние endpoints.

## Репозиторий

Публичный репозиторий:

```text
https://github.com/terentev-space/fanout-relay
```

Default branch: `master`.

Клонирование:

```sh
git clone https://github.com/terentev-space/fanout-relay.git
cd fanout-relay
```

## Требования

- Go 1.22 или новее.
- Доступ к сети для скачивания Go modules.
- Опционально: Docker и Docker Compose.

## Быстрый Старт

Создайте локальный config из примера:

```sh
cp config.example.yml config.yml
```

Проверьте config:

```sh
go run ./cmd/proxy --config ./config.yml --check-config
```

Ожидаемый вывод:

```text
config ok
```

Запустите relay:

```sh
go run ./cmd/proxy --config ./config.yml
```

По умолчанию example config слушает `:8080`.

## Сборка

Собрать локальный binary:

```sh
go build -o fanout-relay ./cmd/proxy
./fanout-relay --config ./config.yml
```

Показать версию приложения:

```sh
./fanout-relay --version
```

Вывод версии также содержит год сборки, автора и URL проекта. Релизные сборки вшивают версию из тега и год сборки на этапе компиляции.

## Релиз

Релизные бинарники собираются GitHub Actions workflow `Release`. Он запускается при push тега версии в формате `vX.Y.Z`, например `v0.1.0`.

Перед релизом:

```sh
go test ./...
```

Обновите `CHANGELOG.md`, закоммитьте изменения и отправьте их в `master`:

```sh
git add CHANGELOG.md
git commit -m "Prepare v0.1.0 release"
git push origin master
```

Создайте и отправьте annotated tag:

```sh
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

После push тега GitHub Actions соберет архивы для Linux, macOS и Windows, создаст `SHA256SUMS` и опубликует GitHub Release. Версия внутри бинарника берется из имени тега, год сборки вшивается на этапе компиляции, и оба значения доступны через:

```sh
./fanout-relay --version
```

## Docker Compose

Сначала создайте `config.yml`:

```sh
cp config.example.yml config.yml
```

Запустите сервис:

```sh
docker compose up --build
```

Файл `docker-compose.yml` монтирует локальный config как `/app/config.yml`:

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

Проверить config внутри контейнера:

```sh
docker compose run --rm fanout-relay --config /app/config.yml --check-config
```

## Деплой Через Systemd

Для production на Ubuntu или Debian положите binary и config в стабильные пути и запускайте relay от отдельного service user.

Соберите binary:

```sh
go build -o fanout-relay ./cmd/proxy
```

Установите файлы:

```sh
sudo useradd --system --no-create-home --shell /usr/sbin/nologin fanout-relay
sudo install -m 0755 fanout-relay /usr/local/bin/fanout-relay
sudo install -d -m 0750 -o fanout-relay -g fanout-relay /etc/fanout-relay
sudo install -m 0640 -o fanout-relay -g fanout-relay config.example.yml /etc/fanout-relay/config.yml
```

Создайте `/etc/systemd/system/fanout-relay.service`:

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

Проверьте и запустите:

```sh
sudo -u fanout-relay /usr/local/bin/fanout-relay --config /etc/fanout-relay/config.yml --check-config
sudo systemctl daemon-reload
sudo systemctl enable --now fanout-relay
sudo systemctl status fanout-relay
```

Если relay должен принимать публичный трафик на `80` или `443`, поставьте перед ним Nginx, Caddy или другой reverse proxy, а `server.listen` оставьте на непривилегированном порту, например `:8080`.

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

## Конфигурация

Fanout Relay использует YAML config. Начните с `config.example.yml` и не храните настоящий `config.yml` в git.

Top-level sections:

- `server`: listener, timeouts, body size limit и trusted proxies.
- `ui`: настройки optional browser UI.
- `routes`: route matching, validation, modification, response policy и targets.

Минимальная структура:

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

## Как Работает Запрос

Для каждого входящего запроса:

1. Генерируется `request_id`.
2. Body читается как raw bytes с лимитом `server.max_body_size_mb`.
3. Client IP определяется с учетом `server.trusted_proxies`.
4. Request path сопоставляется с enabled routes.
5. Из path извлекаются args и применяются defaults.
6. Выполняется валидация method, IP, args, headers и queries.
7. Применяются modification rules.
8. Рендерятся target URLs.
9. Запрос пересылается во все настроенные targets.
10. Target results логируются в stdout и optional log endpoints.
11. Клиент получает response согласно `route.response.mode`.

Если validation не проходит, запрос не пересылается, а клиент получает JSON error response.

## Routes И Path Args

Routes используют простые path patterns:

```text
/webhooks/service1/{arg0}/{arg1?}
```

Поддерживаемые segment types:

- Static segment: `/webhooks`
- Required argument: `{arg0}`
- Optional argument: `{arg1?}`

Для optional path arguments стоит задавать defaults в `routes[].defaults.args`.

## Validation

Validation rules можно применять к path args, headers и query params.

Поддерживаемые поля:

- `type`: `string`, `int`, `float` или `bool`.
- `required`: значение обязательно.
- `default`: fallback value для optional values.
- `allowed`: exact allow-list.
- `regex`: regular expression, которому должно соответствовать значение.
- `equals`: exact required value.
- `contains`: required substring.
- `min` и `max`: numeric bounds.
- `min_length` и `max_length`: string length bounds.

IP validation поддерживает:

- `off`: не проверять client IP.
- `allow`: принимать только перечисленные CIDRs или IPs.
- `deny`: отклонять перечисленные CIDRs или IPs.

## Modification Rules

Modification rules можно применять к path args, headers и query params.

Поддерживаемые actions:

- `set`: установить значение.
- `remove`: удалить значение.
- `lowercase`: привести значение к lowercase.
- `uppercase`: привести значение к uppercase.
- `replace`: заменить `old` на `new`.

Пример:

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

Templates используют простую строковую замену. Они не выполняют код, conditions, loops или functions.

Основные variables:

- `{{request.id}}`
- `{{request.method}}`
- `{{request.path}}`
- `{{request.raw_query}}`
- `{{client.ip}}`
- `{{route.name}}`
- `{{target.name}}`
- `{{arg.<name>}}`, например `{{arg.arg0}}`
- `{{query.<name>}}`
- `{{header.<name>}}`

Legacy path placeholders вроде `{arg0}` тоже поддерживаются в target URLs.

## Targets

Каждый route может пересылать запрос в один или несколько targets:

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

- `off`: не отправлять external logs.
- `message`: отправить compact JSON message.
- `message_url`: включить rendered target URL.
- `full`: включить request и response details. Используйте осторожно с sensitive payloads.

## Response Modes

- `first_success`: вернуть первый successful target response, иначе вернуть `fail_status`.
- `all_success`: вернуть success только если все targets successful.
- `always_200`: всегда вернуть `success_status`; удобно для webhook providers, где retries нежелательны.
- `aggregate`: вернуть JSON summary по всем target results.

## UI Panel

Optional UI включается в config:

```yaml
ui:
  enabled: true
  path: "/_ui/"
  access_key: "change-me"
```

После включения откройте:

```text
http://localhost:8080/_ui/
```

UI предоставляет:

- Overview активных routes.
- Test request form.
- Dry-run previews.
- Generated `curl` commands.
- Live request history.

В production используйте сильный `access_key` и размещайте UI за trusted network или reverse proxy.

## Source IP

Fanout Relay использует `server.trusted_proxies`, чтобы определить, когда forwarded IP headers можно доверять.

Он может добавлять или обновлять:

- `X-Forwarded-For`
- `X-Real-IP`
- Optional custom headers через modification rules.

Relay не сохраняет исходный TCP source IP при forwarding, потому что outbound requests создаются заново через HTTP client.

## Error Responses

Ошибки возвращаются как JSON:

```json
{
  "error": "route_not_found",
  "request_id": "..."
}
```

Частые error codes:

- `route_not_found`
- `method_not_allowed`
- `validation_failed`
- `body_too_large`
- `target_failed`
- `request_timeout`

## Тестирование

Запустить все tests:

```sh
go test ./...
```

Запустить tests с race detection:

```sh
go test -race ./...
```

Проверить example config:

```sh
go run ./cmd/proxy --config ./config.example.yml --check-config
```

## Production Notes

- Держите реальные `config.yml` вне git.
- Проверяйте config через `--check-config` перед deploy.
- Задавайте строгие лимиты `server.max_body_size_mb`.
- Указывайте в `server.trusted_proxies` только реальные trusted proxy или load balancer ranges.
- Используйте `ips.mode: "allow"` для providers с известными IP ranges.
- Избегайте `full` log mode для sensitive payloads без строгой необходимости.
- Используйте короткие target timeouts, если webhook clients не должны ждать медленные backends.
- Собирайте stdout logs через Docker logs, systemd journal или logging agent.

## Security

Пожалуйста, сообщайте об уязвимостях приватно. См. [SECURITY.md](SECURITY.md).

## Contributing

Contributions welcome. См. [CONTRIBUTING.md](CONTRIBUTING.md).

## Third-Party Notices

Информация о лицензиях сторонних зависимостей находится в [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## License

Fanout Relay распространяется под [MIT License](LICENSE).
