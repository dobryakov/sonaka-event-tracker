# Эталонный PHP-клиент (UDP)

Отправка одного события в формате контракта `specs/001-event-payload-udp/contracts/event-payload.schema.json`.

## Только Docker

Команды не выполняются на хосте: используйте `docker compose` из **корня репозитория**.

Предварительно: `cp .env.example .env`, затем поднимите стек (`docker compose up --build`). Отправка:

```bash
docker compose --profile tools run --rm php-client
```

Скрипт читает переменные окружения (можно задать в `.env` или через `-e` у `docker compose run`).

## Переменные окружения

| Переменная | Обязательность | Описание |
|------------|----------------|----------|
| `EVENT_UDP_HOST` | да* | Хост приёмника; в compose по умолчанию задаётся как `ingest`. |
| `EVENT_UDP_PORT` | да* | UDP-порт (число). |
| `EVENT_SYSTEM_NAME` | нет | По умолчанию `demo-system`. |
| `EVENT_OBJECT_ID` | нет | По умолчанию `object-1`. |
| `EVENT_EVENT_NAME` | нет | По умолчанию `demo.event`. |
| `EVENT_METADATA_JSON` | нет | JSON-объект строкой; по умолчанию `{}`. |
| `EVENT_TIME` | нет | RFC 3339, например `2026-04-13T12:00:00.000Z`. |

\*В `docker-compose.yml` для сервиса `php-client` заданы `EVENT_UDP_HOST` и `EVENT_UDP_PORT`; при ручном `docker compose run` переопределяйте при необходимости.
