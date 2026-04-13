# Implementation Plan: Модель события и приём по UDP

**Branch**: `001-event-payload-udp` | **Date**: 2026-04-13 | **Spec**: [spec.md](./spec.md)  
**Input**: Feature specification from `/specs/001-event-payload-udp/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Реализовать сервис учёта событий с **UDP-приёмником**: одна датаграмма — один JSON-объект (UTF-8), валидация по контракту, сохранение в **MySQL** через **миграции**. Эталонный **PHP-клиент** отправляет те же полезные нагрузки. Весь стек поднимается **только через Docker Compose** (три роли: MySQL, сервер приложения, PHP-клиент); конфигурация — **`.env` + compose**. Отказы приёма (парсинг, лимит размера, нарушение обязательных полей) **логируются** без записи в учёт. Значение лимита размера датаграммы по умолчанию: **8192 байта** полезной нагрузки (настраивается).

## Technical Context

**Language/Version**: Go 1.22+ (сервер приложения); PHP 8.3+ (эталонный клиент)  
**Primary Dependencies**: сервер — стандартная библиотека `net` для UDP, драйвер MySQL (например `github.com/go-sql-driver/mysql`), миграции `github.com/golang-migrate/migrate` (или эквивалент с SQL-файлами); клиент — встроенные UDP-сокеты PHP (`socket_*`)  
**Storage**: MySQL 8.x (таблица событий по схеме из data-model; эволюция только миграциями)  
**Testing**: Go — `go test`, интеграционные тесты против MySQL (Testcontainers или профиль `docker compose`); PHP-клиент — минимальные smoke-тесты или сценарий из quickstart  
**Target Platform**: Linux-контейнеры (amd64/arm64), оркестрация Docker Compose  
**Project Type**: multi-service (UDP ingest + эталонный CLI/скрипт на PHP в отдельном контейнере)  
**Performance Goals**: соответствие **SC-002** — в контролируемой среде задержка «отправка → запись видна при проверке» ≤ 5 с в p95 (без внешних сетей); горизонтальная нагрузка вне scope v1  
**Constraints**: лимит размера датаграммы (**FR-008**); отсутствие обязательной аутентификации UDP (**FR-007**); идемпотентность не требуется — каждая успешная датаграмма — отдельная запись (см. spec Edge Cases)  
**Scale/Scope**: одна таблица событий, один UDP-порт приёма, эталонный клиент для проверки интеграции; отчёты/UI вне фичи

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Сверка с `.specify/memory/constitution.md` (Sonaka Event Tracker):

- [x] **Контейнеры**: всё исполнение стека — через Docker Compose; нет обязательного запуска БД/приложения/PHP-клиента на хосте.
- [x] **Топология**: три сервиса — MySQL, приложение, PHP-клиент в compose; изменения состава задокументированы или вынесены в Complexity Tracking.
- [x] **Домен**: приём и учёт событий от внешних клиентов отражены в плане и спецификации.
- [x] **UDP**: сервер — UDP-эндпоинт; PHP-клиент — взаимодействие по UDP; контракты это отражают.
- [x] **Модель события**: имя системы клиента, ID объекта, имя события, метаданные JSON, timestamp — согласованы с data-model и хранилищем.
- [x] **Миграции (принцип VI)**: схема БД вводится и меняется только через файлы миграций в репозитории.
- [x] **Конфигурация (принцип VII)**: параметры (DSN MySQL, адрес/порт UDP, лимит датаграммы и т.д.) через `.env` / переменные compose, без захардкоженных секретов.

### Повторная сверка после Phase 1

Дизайн (data-model, контракт JSON, quickstart) сохраняет все пункты выше; отклонений от конституции нет — **Complex Tracking не заполняется**.

## Project Structure

### Documentation (this feature)

```text
specs/001-event-payload-udp/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
docker-compose.yml
.env.example
server/
├── cmd/ingest/main.go          # точка входа UDP-сервиса
├── internal/ # обработка датаграмм, валидация, репозиторий
├── migrations/                 # SQL-миграции MySQL (только здесь — схема)
├── Dockerfile
└── go.mod

php-client/
├── bin/send-event.php          # эталонная отправка (или public/index.php — по условию образа)
├── Dockerfile
└── composer.json               # опционально, если понадобятся зависимости

tests/                          # при появлении кода: интеграционные/контрактные тесты
```

**Structure Decision**: монорепозиторий с каталогами `server/` (Go) и `php-client/` (эталонный клиент) плюс корневой `docker-compose.yml` и шаблон `.env.example`. Схема БД — только в `server/migrations/`. Такая раскладка соответствует конституции (три сервиса в compose) и изолирует контракт транспорта (JSON по UDP) от кода клиента и сервера.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
