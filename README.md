# Система аналитики личных трат

Домашние задания по дисциплине «Язык Go». [Условия заданий](specifications/).

Gateway принимает HTTP-запросы, Ledger проверяет бюджеты и хранит данные в PostgreSQL. Redis кеширует отчёты на 30 секунд. Суммы в API указаны в копейках.

## Запуск

Нужны Go и Docker. Из корня репозитория:

```sh
docker compose up -d --wait db redis
cd services/ledger
go run ./cmd/goose up
cd ../..
docker compose up -d --build --wait gateway
curl localhost:8080/ping
docker compose exec gateway wget -qO- http://localhost:8080/ping
docker compose ps
```

Gateway работает на `localhost:8080`, база внутри сети доступна как `db`, кеш — как `redis`. Ledger используется как библиотека и отдельно в Compose не запускается. Остановка: `docker compose down`; данные остаются в томе.

Оба Dockerfile используют двухэтапную сборку. Контекст — корень репозитория, поскольку Gateway зависит от соседнего модуля Ledger:

```sh
docker build -f services/gateway/Dockerfile -t finance-gateway .
docker build -f services/ledger/Dockerfile -t finance-ledger .
```

Для отдельного запуска Gateway после миграций (Compose Gateway должен быть остановлен):

```sh
docker run --rm --name finance-gateway -p 8080:8080 -e DATABASE_URL=postgres://postgres:postgres@host.docker.internal:5432/cashapp?sslmode=disable -e REDIS_ADDR=host.docker.internal:6379 finance-gateway
```

Остановить его можно командой `docker stop finance-gateway`.

[Настройки](.env.example) задаются через переменные окружения: `DATABASE_URL` или `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`; для Redis — `REDIS_ADDR`, `REDIS_DB`, `REDIS_PASSWORD`. Для локального запуска подходят значения по умолчанию.

В Compose подключения Gateway заданы внутри файла; внешние порты меняются через `DB_PORT`, `REDIS_PORT`, `GATEWAY_PORT`, таймаут — через `REQUEST_TIMEOUT`.

Миграции Goose запускаются из `services/ledger`: `go run ./cmd/goose up`, откат — `go run ./cmd/goose down`. Откат удаляет таблицы с данными.

## API

| Метод | Путь | Действие |
|---|---|---|
| GET | `/ping` | Проверить работу сервера |
| POST / GET | `/api/budgets` | Задать бюджет / получить список |
| POST / GET | `/api/transactions` | Добавить транзакцию / получить список |
| POST | `/api/transactions/bulk?workers=4` | Импортировать массив транзакций |
| GET | `/api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Получить отчёт |

Успешный POST возвращает `201` (bulk — `200`), GET — `200`. Ошибки: `400` — неверные данные, `409` — превышение бюджета, `500` — внутренняя ошибка. Формат: `{"error":"описание"}`.

Примеры запросов:

```sh
curl localhost:8080/api/budgets -H 'Content-Type: application/json' -d '{"category":"Food","limit":500000}'
curl localhost:8080/api/transactions -H 'Content-Type: application/json' -d '{"amount":45000,"category":"Food","description":"Lunch","date":"2026-11-02"}'
curl localhost:8080/api/transactions
curl localhost:8080/api/budgets
curl 'localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30'
curl 'localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30'
```

Два запроса отчёта покажут `cache miss` и `cache hit` в логах. Новые траты появятся в закешированном отчёте после истечения TTL. Транзакция сверх бюджета отклоняется без сохранения.

## Тесты

Выполните отдельно из `services/ledger` и `services/gateway`:

```sh
go test ./... -cover -coverprofile=cover.out
go vet ./...
go tool cover -html=cover.out -o cover.html
```

Текущее покрытие показывает `go tool cover -func=cover.out`.

Для проверки работающего контейнера задайте `CONTAINER_TEST_URL=http://localhost:8080` и выполните из `services/gateway` команду `go test -count=1 -run TestContainerAPI -v ./internal/api`. Используйте отдельный тестовый стенд: проверка сохраняет бюджеты и транзакции.

Для интеграционной проверки запустите PostgreSQL и Redis, задайте `RUN_DATABASE_TESTS=1` и выполните из `services/gateway`:

```sh
go test -count=1 -run TestPostgresAndRedis -v ./internal/api
```

Тест проверяет миграции, API, лимиты, сохранение данных и кеш. Он удаляет свою временную SQL-схему и ключ отчёта за январь 2040 года в Redis.

## Пакетный импорт (ДЗ 10)

`POST /api/transactions/bulk?workers=4` принимает массив транзакций в формате одиночного POST. По умолчанию — 4 воркера, допустимо от 1 до 32.

```sh
curl 'localhost:8080/api/transactions/bulk?workers=4' -H 'Content-Type: application/json' -d '[{"amount":100,"category":"Food","date":"2026-12-07"},{"amount":0,"category":"Food","date":"2026-12-07"}]'
```

Пример ответа при достаточном бюджете: `{"accepted":1,"rejected":1,"errors":[{"index":1,"error":"transaction amount must be positive"}]}`. Индексы начинаются с нуля. Частичные отказы возвращаются с `200`, неверный JSON или число воркеров — с `400`, отмена/таймаут — с `504` и JSON-ошибкой.

Импорт не атомарный: уже сохранённые записи остаются при отмене. Сервис возвращает частичную сводку обработанных элементов; не начатые задания в счётчики не входят. При конкуренции за бюджет порядок принятых записей не гарантируется. Пустой массив возвращает нулевые счётчики и `errors: []`.

Проверка гонок: `go test -race ./...` отдельно в обоих модулях. Интеграционный тест также проверяет bulk-импорт через настоящий PostgreSQL.

## Таймауты запросов (ДЗ 9)

Все запросы Gateway получают контекст с таймаутом **2 секунды**. Для изменения задайте `REQUEST_TIMEOUT`, например `50ms` или `5s`, перед запуском. Таймаут и отмена клиентом возвращают `504` и `{"error":"request timed out or canceled"}`.

Отчёт `/api/reports/summary?from=2026-11-01&to=2026-11-30` считает категории параллельно, используя горутины и `sync.WaitGroup`. Контекст передаётся до SQL; heartbeat каждые 300 мс пишет о расчёте и останавливается вместе с ним. На попадании в Redis-кеш расчёт не запускается.

Формат ответа сохранён, суммы — в копейках: `{"from":"2026-11-01","to":"2026-11-30","categories":[{"category":"Food","amount":45000}],"total":45000}`. Некорректный период возвращает `400`.

Для ручной проверки задайте `REQUEST_TIMEOUT=1ms` и запросите ещё не закешированный период. После проверки уберите переменную, чтобы вернуть 2 секунды. Интеграционный тест дополнительно блокирует таблицу и проверяет отмену SQL с ответом `504`, затем успешный запрос после снятия блокировки.

## Архитектура (ДЗ 8)

- `ledger/domain` — сущности, валидация и контракты репозиториев.
- `ledger/service` — интерфейс приложения и бизнес-правила; зависит только от домена.
- `ledger/internal/repository/pg` — SQL и транзакции PostgreSQL.
- `ledger.New(ctx)` — фабрика: подключает PostgreSQL и Redis, собирает сервис и возвращает функцию закрытия ресурсов.
- `gateway/internal/api` — DTO и HTTP-обработчики, получающие сервис через `NewHandler(service)`.

Домен и сервис доступны вне `internal`, поскольку Gateway — отдельный Go-модуль. Gateway вызывает фабрику, откладывает `closeFn()` через `defer` и не обращается к хранилищу напрямую. Пакетный API предыдущих заданий оставлен для совместимости тестов; рабочий HTTP-сервер использует экземпляр сервиса с независимыми подключениями.

## Домашнее задание 1

Отдельная программа выводит имя пользователя, аргументы и версию Go:

```sh
cd exercises/homework-01
go run . first "two words" --demo
```
