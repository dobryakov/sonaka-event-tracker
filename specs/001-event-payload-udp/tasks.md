---
description: "Task list for feature 001-event-payload-udp (UDP JSON ingest + MySQL + PHP client)"
---

# Tasks: Модель события и приём по UDP

**Input**: Design documents from `specs/001-event-payload-udp/`  
**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [data-model.md](data-model.md), [contracts/](contracts/), [research.md](research.md), [quickstart.md](quickstart.md)

**Tests**: В спецификации не зафиксирован обязательный объём автоматических тестов / TDD — задачи на отдельный тестовый каркас не включены; приёмка по сценариям из spec и [quickstart.md](quickstart.md).

**Organization**: Фазы по пользовательским историям (US1 P1, US2 P2) для независимой приоритизации; end-to-end US2 опирается на работающий приёмник US1.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: можно распараллелить (разные файлы, нет зависимости от незавершённой задачи в той же группе)
- **[Story]**: метка пользовательской истории ([US1], [US2])
- В описании указаны пути от корня репозитория

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: каркас репозитория и контейнеров под конституцию (Compose, `.env`, три сервиса).

- [X] T001 Create directory layout `server/cmd/ingest/`, `server/internal/`, `server/migrations/`, `php-client/bin/` per `plan.md`
- [X] T002 [P] Add `docker-compose.yml` with services `mysql`, application server (ingest), and `php-client` on a shared bridge network; no host-only requirement for DB/app/PHP
- [X] T003 [P] Add `.env.example` with documented variables: MySQL credentials, `DATABASE_URL` or DSN parts for server, UDP bind (`EVENT_UDP_ADDR` or host/port split), `EVENT_UDP_MAX_PAYLOAD_BYTES` default **8192**, php-client target host/port; align with `.specify/memory/constitution.md` principle VII
- [X] T004 [P] Initialize Go module `server/go.mod` (Go 1.22+) and add `server/Dockerfile` (multi-stage build, non-root if practical)
- [X] T005 [P] Add `php-client/Dockerfile` (PHP 8.3+ CLI) and optional `php-client/composer.json` if dependencies are needed later

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: миграции, конфигурация, логирование, доступ к MySQL — **до** пользовательских историй.

**Критично:** работа по US1/US2 не начинается до готовности хранилища и конфигурации сервера.

- [X] T006 Add SQL migrations `server/migrations/000001_create_tracking_events.up.sql` and `000001_create_tracking_events.down.sql` matching `data-model.md` (table name `tracking_events`)
- [X] T007 Implement migration apply on startup using `github.com/golang-migrate/migrate` (or equivalent) in `server/internal/migrate/migrate.go` and call from `server/cmd/ingest/main.go`
- [X] T008 [P] Implement configuration load from environment in `server/internal/config/config.go` (MySQL DSN, UDP listen address, max payload bytes with default 8192 per `research.md`)
- [X] T009 [P] Implement structured diagnostic logging (stdout/stderr) in `server/internal/logutil/logutil.go` for accept/reject reasons (FR-005, FR-009)
- [X] T010 Implement MySQL insert for one event in `server/internal/store/event_store.go` mapping fields to columns from `data-model.md`
- [X] T011 Open `*sql.DB` (or connection pool) in `server/cmd/ingest/main.go` using `server/internal/config/config.go` and pass to store

**Checkpoint**: миграции применяются, приложение подключается к MySQL — можно реализовывать UDP-приём (US1).

---

## Phase 3: User Story 1 — Внешняя система фиксирует событие в учёте (Priority: P1), MVP

**Goal**: UDP-приём одной датаграммы = один JSON (UTF-8), валидация по контракту, сохранение строки события; отказы с диагностикой без записи (FR-006, FR-008, FR-009).

**Independent Test**: отправить валидную датаграмму (например `nc -u` или временный отправщик) и убедиться по MySQL, что строка с `system_name`, `object_id`, `event_name`, `metadata`, `event_time` соответствует payload; проверить fallback времени и отклонение битого JSON.

### Implementation for User Story 1

- [X] T012 [US1] Implement UTF-8 payload read, size limit before full parse, and decode of exactly one JSON object in `server/internal/ingest/decode.go`
- [X] T013 [US1] Implement semantic validation (required keys, types, non-empty trimmed strings, `metadata` is object) per `contracts/event-payload.schema.json` in `server/internal/ingest/validate.go`
- [X] T014 [US1] Implement `event_time` resolution (RFC 3339 / server receive time fallback) in `server/internal/ingest/time.go` per FR-002
- [X] T015 [US1] Implement UDP read loop and dispatch in `server/internal/ingest/server.go` using `net` package and configured listen address
- [X] T016 [US1] Wire pipeline decode → validate → time → `event_store.Insert` and structured reject logs in `server/internal/ingest/handler.go`
- [X] T017 [US1] Complete `server/cmd/ingest/main.go`: run migrations, start UDP server, graceful shutdown on signals

**Checkpoint**: US1 выполняет ценность продукта — события из внешней системы сохраняются в MySQL.

---

## Phase 4: User Story 2 — Эталонный клиент подтверждает интеграцию (Priority: P2)

**Goal**: PHP-клиент в контейнере отправляет тот же JSON-контракт на UDP-сервер; сценарий из quickstart выполняется только через Compose.

**Independent Test**: `docker compose run` эталонного клиента → запись в MySQL; без запуска MySQL/сервера/PHP на хосте.

### Implementation for User Story 2

- [X] T018 [P] [US2] Implement `php-client/bin/send-event.php` (UDP `socket_*`, JSON body matching `contracts/event-payload.schema.json`, host/port from env)
- [X] T019 [P] [US2] Add `php-client/README.md` with required env vars and example `docker compose run` invocation
- [X] T020 [US2] Finalize `php-client` service in `docker-compose.yml` (image build, `env_file` / environment, `depends_on`, default command to run `send-event.php`)
- [X] T021 [US2] Update `quickstart.md` with actual service names, ports, and copy-paste commands from `docker-compose.yml`

**Checkpoint**: интегратор может повторить quickstart в контейнерах (конституция I).

---

## Phase 5: Polish & Cross-Cutting Concerns

**Purpose**: операторская документация, предупреждения по FR-007, финальная сверка.

- [X] T022 [P] Add operator/integration note on unauthenticated UDP and network perimeter (FR-007) in `README.md` or `docs/deployment-udp.md`
- [X] T023 [P] Document default `EVENT_UDP_MAX_PAYLOAD_BYTES=8192` and tuning in `.env.example` comments and `README.md`
- [X] T024 Execute manual validation per `quickstart.md` and `spec.md` success criteria; fix discrepancies in compose, env template, or quickstart

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1** → **Phase 2** → **Phase 3 (US1)** → **Phase 4 (US2)** → **Phase 5**
- **US2 E2E** (отправка PHP → запись в БД) требует завершённого UDP-пайплайна **US1**; задачи T018–T019 (код клиента и README) можно вести параллельно с поздними задачами US1 после Phase 2, но T020–T021 и приёмочный прогон — после работающего приёмника.

### User Story Dependencies

- **US1**: после Phase 2, без зависимости от US2.
- **US2**: код клиента — после Phase 2; интеграционная проверка — после US1.

### Within US1

- T012 → T013 → T014 (контракт и время опираются на декодированную модель)
- T015–T016 зависят от T012–T014 и Phase 2 store
- T017 — последняя в US1

### Parallel Opportunities

- **Phase 1**: T002, T003, T004, T005 параллельно после T001 (или T001 совместно с T002–T005 при согласовании имён сервисов).
- **Phase 2**: T008 и T009 параллельно; T010 после T006; T007 после T006.
- **US2**: T018 и T019 параллельно.
- **Phase 5**: T022 и T023 параллельно.

---

## Parallel Example: User Story 1 (Foundation)

```bash
# После T006: параллельно можно вести:
# - T008: server/internal/config/config.go
# - T009: server/internal/logutil/logutil.go
```

## Parallel Example: User Story 2

```bash
# После Phase 2 (и по возможности параллельно с финалом US1):
Task: php-client/bin/send-event.php
Task: php-client/README.md
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Phase 1 + Phase 2  
2. Phase 3 (US1)  
3. Остановиться и проверить Independent Test для US1 (MySQL + отправка датаграммы)

### Incremental Delivery

1. Foundation готова → US1 (MVP) → проверка  
2. US2 → обновление quickstart → полный сценарий для интеграторов  
3. Phase 5 — предупреждения и документация для операторов

### Parallel Team Strategy

- После Phase 2: разработчик A — US1 (ingest), разработчик B — US2 (PHP + compose polish), с синхронизацией на контракте `contracts/event-payload.schema.json`.

---

## Notes

- Все задачи используют формат `- [X] Tnnn ...` с путями в описании.  
- Метки [US1]/[US2] только у фаз пользовательских историй и Polish без story.  
- Чекпоинты позволяют остановиться на MVP после US1.
