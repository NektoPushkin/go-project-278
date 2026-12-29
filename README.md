# Сокращатель ссылок (Go)

| [![hexlet-check](https://github.com/NektoPushkin/go-project-278/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/NektoPushkin/go-project-278/actions)|[![shortcutter-tests](https://github.com/NektoPushkin/go-project-278/actions/workflows/shortcutter-tests.yml/badge.svg)](https://github.com/NektoPushkin/go-project-278/actions/workflows/shortcutter-tests.yml)|

Спроектируйте приложение для удобных ссылок

Сервис коротких ссылок: создаёт короткие адреса, редиректит по ним и логирует переходы.

Учебный проект Хекслета: https://ru.hexlet.io/programs/go

## Возможности

- Создание короткой ссылки: имя генерируется автоматически или задаётся через `short_name`;
- Редирект `GET /r/:code` с записью визита (IP, User-Agent, Referer, статус);
- CRUD по ссылкам и список визитов с пагинацией и сортировкой (`range`, `sort`);
- Валидация входных данных через `validator/v10` — при ошибке `422` с картой ошибок по полям;
- Типизированный доступ к БД (sqlc) и миграции (goose);
- Отдача статики и проксирование через Caddy, опциональная интеграция с Sentry.

## Стек

- Go 1.27, [Gin](https://github.com/gin-gonic/gin)
- PostgreSQL + [`pgx/v5`](https://github.com/jackc/pgx), [`sqlc`](https://sqlc.dev), [`goose`](https://github.com/pressly/goose)
- [`validator/v10`](https://github.com/go-playground/validator), [`sentry-go`](https://github.com/getsentry/sentry-go)
- [Caddy](https://caddyserver.com) (reverse proxy + статика), Docker

## API

| Метод | Путь | Описание |
|---|---|---|
| POST | `/api/links` | создать ссылку |
| GET | `/api/links` | список ссылок (`range`, `sort`) |
| GET | `/api/links/:id` | получить ссылку |
| PUT | `/api/links/:id` | обновить ссылку |
| DELETE | `/api/links/:id` | удалить ссылку |
| GET | `/api/link_visits` | список визитов (`range`, `sort`) |
| GET | `/r/:code` | редирект по короткому коду |

Пример создания ссылки:

```bash
curl -X POST http://localhost:8080/api/links \
  -H 'Content-Type: application/json' \
  -d '{"short_name":"abc123","original_url":"https://example.com"}'
```

При ошибке валидации возвращается `422` с картой ошибок по полям:

```json
{
  "errors": {
    "original_url": "Key: 'ShortParams.original_url' Error:Field validation for 'original_url' failed on the 'http_url' tag"
  }
}
```

## Переменные окружения

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `DATABASE_URL` | — | DSN PostgreSQL |
| `BACKEND_PORT` | `8080` | порт Go-приложения |
| `PORT` | `80` | порт Caddy |
| `URL` | `http://localhost:8080` | базовый URL для `short_url` |
| `SENTRY_DSN` | — | DSN Sentry (опционально) |
| `CORS_ALLOWED_ORIGINS` | — | origin'ы через запятую (пусто — CORS выключен) |
| `TRUSTED_PROXIES` | `127.0.0.1` | IP/CIDR доверенных прокси |
| `TRUSTED_PLATFORM` | `CF-Connecting-IP` | заголовок платформы для реального IP |
| `DB_MAX_OPEN_CONNS` | `10` | макс. соединений к БД |
| `DB_MAX_IDLE_CONNS` | `10` | макс. idle-соединений |
| `DB_CONN_MAX_LIFETIME` | `30` | время жизни соединения, мин |
| `DB_CONN_MAX_IDLETIME` | `5` | макс. простой соединения, мин |

## Установка

Требования: Go 1.27+, PostgreSQL. Для `make build`/`make lint` — [`golangci-lint`](https://golangci-lint.run/).

```bash
git clone https://github.com/NektoPushkin/go-project-278.git
cd go-project-278
```

### Запуск локально

```bash
export DATABASE_URL=postgres://postgres:postgres@localhost:5432/shortcutter?sslmode=disable
make migrate-up
go run .
```

Приложение поднимется на `http://localhost:8080`.

### Запуск в Docker

```bash
docker build -t shortcutter .
docker run -p 80:80 -e DATABASE_URL='postgres://...' -e URL='http://localhost' shortcutter
```

Контейнер по [`bin/run.sh`](bin/run.sh) применяет миграции, запускает Go-приложение и Caddy.

## Команды

```bash
make setup          # загрузка зависимостей и проверка сборки
make build          # линтер + сборка в bin/api
make lint           # golangci-lint
make test-coverage  # тесты с порогом покрытия (нужен TEST_DATABASE_URL)
make migrate-up     # применить миграции
make migrate-down   # откатить миграции
```

## Тесты

Интеграционные тесты используют реальный PostgreSQL:

```bash
export TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/shortcutter_test?sslmode=disable
make test-coverage
```

## Структура

```
main.go             точка входа
internal/config     конфигурация из переменных окружения
internal/handlers   HTTP-хендлеры (ссылки, редирект, ошибки, валидация)
db/queries          SQL-запросы для sqlc
db/generated        сгенерированный код sqlc
db/migrations       миграции goose
package.json        npm-зависимости фронтенда (@hexlet/project-url-shortener-frontend)
bin/run.sh          entrypoint контейнера: миграции, приложение, Caddy
Caddyfile           конфиг Caddy (статика + reverse proxy)
Dockerfile          сборка образа (фронтенд + бэкенд + runtime)
Makefile            команды: setup, build, lint, test-coverage, migrate
sqlc.yml            конфиг sqlc
.golangci.yml       конфиг golangci-lint
.github/workflows   CI: hexlet-check, shortcutter-tests
```

## Использование

Проект развернут на [pushkin-shortcutter.onrender.com](https://pushkin-shortcutter.onrender.com/).

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.ru/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
