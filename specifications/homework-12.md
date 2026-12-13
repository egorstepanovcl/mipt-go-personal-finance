# Домашнее задание 12

## Информация о задании

**Дисциплина:** Язык Go  
**Тема:** Тема 12. Продвинутая инфраструктура. Kubernetes и мониторинг  
**Форма проверки:** Самопроверка. Студент выполняет задание и самостоятельно проверяет его.  
**Время выполнения:** 2 часа  
**Цель задания:** Научиться придавать проекту практичный продакшен-вид:

- вся конфигурация — через переменные окружения;
- управление — через Makefile;
- стенд разворачивается одной командой локально и может быть запущен на удалённой виртуальной машине с Docker Compose.

Добавить корректное завершение сервиса и готовность `/ready`.

**Инструменты для выполнения ДЗ:** Go, GitHub или другой подобный веб-сервис для хостинга IT-проектов и их совместной разработки, Docker Compose, Linux, PostgreSQL.  
**Правила приёма работы:** Прикрепить ссылку на выполненную работу в GitHub.  
**Дедлайн:** Срок сдачи — 7 дней после окончания вебинара.

## Критерии оценки

### Задание считается выполненным, если:

- прикреплена ссылка на репозиторий с выполненным заданием;
- доступ к репозиторию открыт;
- код даёт правильный ответ к задаче.

### Задание не выполнено, если:

- репозиторий с заданием не прикреплён или отсутствует доступ по ссылке;
- код выдаёт ошибку или даёт неправильный ответ.

> **Обратите внимание:**  
> Данное домашнее задание — промежуточный этап подготовки итогового проекта. Оно не входит в систему оценки по дисциплине, его выполнение не принесёт вам баллов в итоговую оценку. Но не пренебрегайте его выполнением, этот этап нужен, чтобы вы могли полностью разобраться в предмете и выполнить индивидуальный проект на высокий балл.

## В этом задании необходимо работать в двух сервисах и в инфраструктуре

- **Ledger** — выделяется в отдельный процесс с gRPC-сервером.
- **Gateway** — становится gRPC-клиентом: все HTTP-эндпоинты вызывают Ledger по gRPC.
- **Docker Compose** — разворачивает `db + ledger + gateway`.
- **Опционально** — чек-лист по развёртыванию на виртуальной машине.

### Задание 1

Создайте в корне репозитория каталог:

```text
proto/ledger/v1/
```

и файл:

```text
ledger.proto
```

В нём опишите:

- сообщения `Transaction`, `Budget` — поля, соответствующие доменным моделям;
- `CreateTransactionRequest`;
- `CreateBudgetRequest`;
- `ListTransactionsResponse`;
- `ListBudgetsResponse`;
- сообщение для отчёта, например:

```proto
ReportSummaryRequest {
  string from;
  string to;
}
```

и:

```proto
ReportSummaryResponse {
  map<string, double> totals = 1;
}
```

Сервис `LedgerService` должен содержать методы:

```proto
rpc AddTransaction(CreateTransactionRequest) returns (Transaction);
rpc ListTransactions(google.protobuf.Empty) returns (ListTransactionsResponse);
rpc SetBudget(CreateBudgetRequest) returns (Budget);
rpc ListBudgets(google.protobuf.Empty) returns (ListBudgetsResponse);
rpc GetReportSummary(ReportSummaryRequest) returns (ReportSummaryResponse);
```

Поля, названия и типы подберите сами — строки, числа, даты — придерживаясь ваших текущих моделей.

### Задание 2

Установите плагины:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Сгенерируйте код в оба сервиса, чтобы Gateway и Ledger импортировали свой локальный сгенерированный пакет без лишних модулей.

#### Генерация в пакет Ledger

```bash
protoc -I ./proto \
  --go_out=./ledger --go_opt=paths=source_relative \
  --go-grpc_out=./ledger --go-grpc_opt=paths=source_relative \
  proto/ledger/v1/ledger.proto
```

#### Генерация в пакет Gateway

```bash
protoc -I ./proto \
  --go_out=./gateway --go_opt=paths=source_relative \
  --go-grpc_out=./gateway --go-grpc_opt=paths=source_relative \
  proto/ledger/v1/ledger.proto
```

Добавьте краткое описание этих команд в `README.md` или цель:

```text
make proto
```

### Задание 3

В Ledger создайте gRPC-сервер.

Инициализируйте зависимости:

- подключение к базе данных;
- сервис бизнес-логики из домашнего задания 8.

Реализуйте серверный тип, удовлетворяющий сгенерированному интерфейсу `LedgerServiceServer`, и проксируйте вызовы к вашему слою сервиса:

- `AddTransaction` → валидация / правило бюджета → вставка в базу данных → вернуть `Transaction`;
- `ListTransactions` → чтение из базы данных → вернуть список;
- `SetBudget` / `ListBudgets` → работа с бюджетами;
- `GetReportSummary` → конкурентный расчёт из домашнего задания 9 → вернуть суммы по категориям.

Сопоставляйте доменные ошибки в gRPC-статусы:

- невалидные данные → `codes.InvalidArgument`;
- «превышен бюджет» → `codes.FailedPrecondition` или `codes.Aborted`;
- внутренние ошибки → `codes.Internal`.

Запустите сервер на:

```text
0.0.0.0:50051
```

Порт возьмите из переменной окружения, по умолчанию:

```text
50051
```

### Задание 4

Обновите Gateway так, чтобы все HTTP-эндпоинты вызывали Ledger по gRPC.

На старте приложения создайте gRPC-клиент.

Адрес возьмите из переменной окружения:

```text
LEDGER_ADDR
```

Например, в Compose:

```text
ledger:50051
```

локально:

```text
localhost:50051
```

В обработчиках HTTP:

- `POST /api/transactions`;
- `GET /api/transactions`;
- `POST /api/budgets`;
- `GET /api/budgets`;
- `/api/reports/summary`;
- `POST /api/transactions/bulk`;

необходимо:

- формировать gRPC-запросы из ваших DTO;
- передавать контекст с таймаутом из middleware из домашнего задания 9;
- интерпретировать коды gRPC-ошибок в HTTP-статусы:

| gRPC-код | HTTP-код |
|---|---:|
| `InvalidArgument` | `400` |
| `FailedPrecondition` / `Aborted` (`budget exceeded`) | `409` |
| `DeadlineExceeded` | `504` |
| Прочие | `500` |

Уберите прямые вызовы доменного сервиса из Gateway.

Теперь вход в бизнес-логику должен выполняться только через gRPC-клиент.

### Задание 5

Расширьте `docker-compose.yml` до:

```text
db + ledger + gateway
```

#### db

Без изменений:

- PostgreSQL;
- `healthcheck`.

#### ledger

Настройте:

- `build: ./ledger`;
- переменные окружения для базы данных (`DATABASE_URL` и пр.);
- порт `50051` не обязательно публиковать наружу, так как взаимодействие выполняется внутри сети Compose;
- `depends_on` от `db`, можно без `healthcheck` на первом шаге.

#### gateway

Настройте:

- `build: ./gateway`;
- `depends_on: [db, ledger]`;
- проброс порта:

```text
8080:8080
```

- переменную:

```text
LEDGER_ADDR=ledger:50051
```

Миграции Goose по-прежнему применяются до старта приложений или вашим `entrypoint`-скриптом, если он есть.

### Задание 6

Разверните стенд и убедитесь, что HTTP-эндпоинты работают, а фактическая логика идёт через gRPC.

1. Запустите БД:

```bash
docker compose up -d db
```

Примените миграции Goose к базе данных, как в домашнем задании 7.

2. Запустите Ledger:

```bash
docker compose up -d ledger
```

Проверьте лог: сервер слушает `:50051`.

3. Запустите Gateway:

```bash
docker compose up -d gateway
```

Проверьте лог: Gateway подключился к `LEDGER_ADDR`.

4. Проверьте HTTP — те же команды cURL, что и раньше:

- `POST /api/budgets`;
- `GET /api/budgets`;
- `POST /api/transactions`;
- `GET /api/transactions`;
- `GET /api/reports/summary?from=…&to=…`;
- `POST /api/transactions/bulk`.

Убедитесь, что при ошибках маппинг кодов соответствует правилам в пункте 4 данного домашнего задания.

**В итоге в проекте:**

**Не меняется:**

- домен;
- сервис;
- репозитории;
- HTTP-контракты наружу.

**Добавляется:**

- `.proto`;
- gRPC-сервер / клиент;
- переменная `LEDGER_ADDR`;
- третий сервис в compose.

### Задание 7

Создайте `Makefile` в корне проекта с целями:

- `make build` — сборка бинаря Gateway и Ledger;
- `make test` — запуск тестов `go test ./…`;
- `make migrate-up` / `make migrate-down` — применение / откат миграций Goose, использует `DATABASE_URL` из `.env`;
- `make compose-up` / `make compose-down` — развернуть / остановить стенд через Docker Compose;
- `make logs` — поток логов Gateway и БД;
- `make proto` — команды `protoc` из пункта 2 данного домашнего задания.

В README зафиксируйте переменные окружения:

- `LEDGER_ADDR`;
- `DATABASE_URL`;
- порты;
- таймауты.

Убедитесь, что `docker-compose.yml` читает переменные окружения — порт, DSN и т. д.

Обновите README, чтобы локальный запуск выглядел как:

```bash
cp .env.example .env     # заполнить значения
make migrate-up          # применить миграции к локальной БД/compose
make compose-up          # поднять db + gateway + ledger

# проверки:
curl http://localhost:8080/ping
curl http://localhost:8080/api/transactions
```

Все цели должны работать, опираясь на `.env` / переменные окружения.

Закоммитьте изменения и обновите репозиторий.

### Задание 8 — выполнение по желанию

Создайте:

```text
gateway/README_DEPLOY.md
```

с пошаговыми командами для публикации стенда на любой виртуальной машине.

Минимальные требования:

- Linux — Ubuntu 22.04+ или другой актуальный дистрибутив;
- 2 vCPU;
- 2 ГБ RAM;
- 1 публичный IP.

Пример содержания чек-листа.

#### Подключение по SSH

```bash
ssh root@<VM_IP>
```

#### Обновление пакетов и установка Docker + Compose-плагина для Ubuntu

```bash
sudo apt update && sudo apt -y upgrade
sudo apt -y install docker.io docker-compose-plugin
sudo usermod -aG docker $USER  # опционально, чтобы запускать без sudo
```

#### Клонирование репозитория и подготовка окружения

```bash
git clone <URL_вашего_репозитория>.git cashapp && cd cashapp
cp .env.example .env   # заполните переменные (DATABASE_URL, LEDGER_ADDR=ledger:50051 и т.д.)
```

#### Открытие нужного порта в фаерволе, если UFW включён

```bash
sudo ufw allow 8080/tcp
```

#### Применение миграций к базе данных

Если база данных находится в compose, убедитесь, что порт проброшен, либо запускайте Goose внутри сети:

```bash
docker compose up -d db

# дождитесь готовности БД, затем:
make migrate-up
```

#### Запуск сервисов

```bash
docker compose up -d ledger gateway
docker compose ps
```

#### Проверка извне

```bash
curl http://<VM_IP>:8080/ping
curl http://<VM_IP>:8080/api/transactions
```

В самом файле перечислите только те команды, которые вы реально используете.

Это будет ваш персональный чек-лист деплоя.

## Чек-лист самопроверки

| Критерии выполнения задания | Отметка о выполнении |
|---|:---:|
| Создан `proto/ledger/v1/ledger.proto` с сообщениями и сервисом `LedgerService` (методы для транзакций, бюджетов, отчёта). | ☐ |
| Установлены `protoc-gen-go` и `protoc-gen-go-grpc`. Код сгенерирован и в Ledger, и в Gateway; добавлена цель `make proto` / описание в README. | ☐ |
| gRPC-сервер стартует (порт из env, по умолчанию `:50051`), методы вызывают слой сервиса. Доменные ошибки маппятся в коды gRPC (`InvalidArgument`, `FailedPrecondition`/`Aborted`, `Internal`). | ☐ |
| На старте создаётся gRPC-клиент по `LEDGER_ADDR`. Все HTTP-эндпоинты вызывают gRPC-методы Ledger, используют контекст с таймаутом. Коды gRPC корректно переведены в HTTP-статусы (`400`, `409`, `504`, `500`). | ☐ |
| В compose добавлен сервис `ledger` (`build` из `./ledger`, env для базы данных). Gateway зависит от `db` и `ledger`, получает `LEDGER_ADDR=ledger:50051`, публикует `8080:8080`. Миграции применяются до старта приложений или entrypoint-скриптом. | ☐ |
| После `docker compose up` HTTP-эндпоинты работают; данные пишутся в базу данных; отчёты и bulk работают. При ошибках видны ожидаемые коды (`400`, `409`, `504`, `500`). | ☐ |
| Код успешно компилируется и выполняется; результаты соответствуют заданным условиям. Изменения закоммичены и загружены в репозиторий. В README описаны генерация proto, переменные среды, команды запуска/проверки. В Makefile есть цель `proto` и команды `compose-up/down`, `migrate-up`. | ☐ |
| **Выполнение по желанию:** добавлен `README_DEPLOY.md` с реальными командами для запуска на виртуальной машине: SSH, установка Docker Compose, `.env`, миграции, запуск, открытие порта, проверка по `http://<IP>:8080/...`. | ☐ |
