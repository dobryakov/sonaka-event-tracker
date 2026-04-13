# Быстрый старт: приём события по UDP

Сценарий рассчитан на **исполнение только в контейнерах**: на хосте нужны Docker Engine и Compose Plugin, без установки Go, PHP и MySQL.

## Предварительные условия

- Docker Engine и Docker Compose Plugin.
- В корне репозитория: `cp .env.example .env` (при необходимости отредактировать переменные).

## Шаги

1. Поднять MySQL и сервис приёма **`ingest`** (UDP по умолчанию `:9000` внутри сети compose):

   ```bash
   docker compose up --build
   ```

2. Дождаться готовности MySQL (healthcheck) и успешного применения миграций в логах `ingest` (без фатальных ошибок).

3. Отправить тестовое событие эталонным PHP-клиентом (профиль **`tools`** — сервис не стартует вместе с `up`):

   ```bash
   docker compose --profile tools run --rm php-client
   ```

   Либо из корня: `make send-event`.

4. Проверить запись в MySQL **из контейнера** (пример для учётки из `.env.example`):

   ```bash
   docker compose exec mysql mysql -usonaka -psonaka sonaka -e "SELECT id, system_name, object_id, event_name, metadata, event_time FROM tracking_events ORDER BY id DESC LIMIT 5\\G"
   ```

   Убедиться, что поля `system_name`, `object_id`, `event_name`, `metadata`, `event_time` соответствуют отправленному JSON.

## Go: модули, тесты, локальная сборка бинарника

Всё через сервис **`go-dev`** (профиль `tools`), без `go` на хосте:

```bash
docker compose --profile tools run --rm go-dev go mod tidy
docker compose --profile tools run --rm go-dev go test ./...
docker compose --profile tools run --rm go-dev go build -o /workspace/server/bin/ingest ./cmd/ingest
```

Или цели `make go-tidy`, `make go-test`, `make go-build`.

## Имена сервисов и порты (compose)

| Сервис     | Назначение |
|------------|------------|
| `mysql`    | MySQL 8.4, том `mysql_data`. |
| `ingest`   | UDP-приёмник; внутри сети слушает `EVENT_UDP_ADDR` (по умолчанию `:9000`). Проброс на хост: `EVENT_UDP_PORT_PUBLISH` → `9000/udp`. |
| `php-client` | Профиль `tools`: одноразовая отправка UDP на хост `ingest`. |
| `go-dev`   | Профиль `tools`: toolchain Go 1.22 с монтированием репозитория. |

## Негативные проверки (кратко)

- Не-UTF-8 или невалидный JSON — записи нет, в логах `ingest` есть диагностика.
- Полезная нагрузка больше лимита — отклонение (**FR-008**).
- Нет обязательного поля контракта — отклонение (**FR-009**).

## Соответствие конституции

MySQL, приложение и PHP-клиент не требуют ручного запуска на хосте; команды разработки и проверки также выполняются в контейнерах (см. корневой `README.md`).
