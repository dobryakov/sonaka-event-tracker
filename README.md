# Sonaka Event Tracker

UDP-приём JSON-событий и запись в MySQL. Стек поднимается через Docker Compose ([конституция](.specify/memory/constitution.md): три роли — MySQL, приложение `ingest`, эталонный `php-client`).

## Политика: только Docker

**Не запускайте на хосте** `go`, `php`, `mysql`, бинарники сервера или клиента. Все команды сборки, тестов и проверок выполняйте через `docker compose` (включая одноразовые контейнеры с профилем `tools`). На машине достаточно Docker Engine и Compose Plugin.

Примеры:

- поднять MySQL и приёмник: `docker compose up --build`;
- эталонная отправка события: `docker compose --profile tools run --rm php-client`;
- Go (модули, тесты, сборка): `docker compose --profile tools run --rm go-dev …` (см. раздел ниже);
- запрос к БД: `docker compose exec mysql mysql -u… -p… sonaka`.

Подробнее: [specs/001-event-payload-udp/quickstart.md](specs/001-event-payload-udp/quickstart.md).

## Примеры: PHP-клиент и MySQL

Сначала поднимите стек: `docker compose up --build` (в отдельном терминале). Учётные данные для MySQL ниже совпадают с `.env.example` (`sonaka` / `sonaka`, БД `sonaka`).

### PHP-клиент с тестовыми данными (контейнер стартует, скрипт выполняется, контейнер удаляется)

Профиль `tools`, флаг `--rm` убирает контейнер после выхода:

```bash
docker compose --profile tools run --rm \
  -e EVENT_SYSTEM_NAME=acme \
  -e EVENT_OBJECT_ID=track-42 \
  -e EVENT_EVENT_NAME=user.signup \
  -e EVENT_METADATA_JSON='{"channel":"readme","trial":true}' \
  -e EVENT_TIME=2026-04-13T12:00:00.000Z \
  php-client
```

### Просмотр таблицы в MySQL (`docker compose exec`)

```bash
docker compose exec mysql mysql -usonaka -psonaka sonaka \
  -e "SELECT id, system_name, object_id, event_name, metadata, event_time FROM tracking_events ORDER BY id DESC LIMIT 10\\G"
```

## Go toolchain в контейнере

Рабочая директория внутри образа: `/workspace/server` (репозиторий смонтирован в `/workspace`).

```bash
docker compose --profile tools run --rm go-dev go mod tidy
docker compose --profile tools run --rm go-dev go test ./...
docker compose --profile tools run --rm go-dev go build -o /workspace/server/bin/ingest ./cmd/ingest
```

Кэш модулей и сборки пишется в `.cache/` в корне репозитория (в `.gitignore`).

## Периметр UDP и лимит датаграммы

См. [docs/deployment-udp.md](docs/deployment-udp.md) и комментарии в `.env.example`.

## Структура

- `server/` — Go-сервис приёма (UDP → MySQL, миграции в `server/migrations/`).
- `php-client/` — эталонный отправитель по UDP.
- `docker-compose.yml` — сервисы `mysql`, `ingest`; профиль `tools` — `php-client` и `go-dev`.
