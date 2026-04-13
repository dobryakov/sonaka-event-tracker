# Пример данных из MySQL (`sonaka`)

Снимок получен из контейнера `mysql` (таблицы после миграций и тестовых событий).

## `tracking_events`

События трекинга: идентификатор объекта, имя события, произвольные метаданные в JSON и время события (микросекунды).

| id | system_name | object_id | event_name | metadata | event_time (UTC) |
|---:|:------------|:----------|:-----------|:---------|:-----------------|
| 1 | demo-system | object-1 | demo.event | `{}` | 2026-04-13 13:50:47.436343 |
| 2 | acme | track-42 | user.signup | `{"trial": true, "channel": "readme"}` | 2026-04-13 12:00:00.000000 |

## `schema_migrations`

Служебная таблица [golang-migrate](https://github.com/golang-migrate/migrate): применённая версия схемы и флаг «грязной» миграции.

| version | dirty |
|--------:|:-----:|
| 1 | нет (`0`) |

---

Чтобы обновить выгрузку:

```bash
docker compose exec mysql mysql -usonaka -psonaka sonaka -e \
  "SELECT id, system_name, object_id, event_name, metadata, event_time FROM tracking_events ORDER BY id;"
```
