# Практическая работа №16 — Интеграционное тестирование API (PostgreSQL в Docker)

Интеграционное тестирование REST API заметок на связке `Gin → сервис → репозиторий (database/sql) → PostgreSQL 16` с подъёмом изолированной базы данных через Docker Compose. Репозиторий организован в ветке `pz16` (или основной ветке) каталога `practice-16`.

## Архитектура и подход к изоляции

- **Среда БД:** контейнер `postgres:16` (`practice-16-pg-1`), проброшен порт `54321:5432`, настроена проверка готовности (`healthcheck` через `pg_isready`).
- **Миграции:** при инициализации тестового сервера применяются схема таблицы `notes` и триггер автообновления `updated_at` (`internal/db/migrate.go`).
- **Очистка данных:** после тестов таблица очищается через `TRUNCATE TABLE notes RESTART IDENTITY` в `t.Cleanup`, чтобы тесты не зависели друг от друга и от порядка выполнения.
- **Границы тестов:** проверяются реальные запросы к PostgreSQL без обращения к внешним сторонним сервисам.

## Структура каталога

```text
practice-16/
├── cmd/
│   └── api/
│       └── main.go                      # точка входа (БД, миграции, запуск сервера)
├── internal/
│   ├── db/
│   │   └── migrate.go                   # создание таблицы notes и триггера updated_at
│   ├── httpapi/
│   │   └── handlers.go                  # Gin-хендлеры (POST, GET, PATCH, DELETE)
│   ├── models/
│   │   └── note.go                      # модели Note и DTO обновления
│   ├── repo/
│   │   └── postgres.go                  # запросы к PostgreSQL (database/sql)
│   └── service/
│       └── service.go                   # бизнес-логика и валидация
├── integration/
│   └── notes_integration_test.go        # интеграционные тесты API с реальной БД
├── docker-compose.yml                   # конфигурация тестового контейнера PostgreSQL 16
├── go.mod                               # модуль pz16
├── go.sum                               # зафиксированные зависимости
└── README.md