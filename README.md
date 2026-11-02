# Система аналитики личных трат

Домашние задания по дисциплине «Язык Go».

## Домашнее задание 1

[Условие](specifications/homework-01.md) · [Код программы](exercises/homework-01/main.go)

Программа выводит имя пользователя из окружения, аргументы командной строки и версию Go.

Для запуска из корня репозитория:

```sh
cd exercises/homework-01
go run . first "two words" --demo
```

## Домашнее задание 2

[Условие](specifications/homework-02.md) · [Gateway](services/gateway/) · [Ledger](services/ledger/)

Два отдельных Go-модуля. Gateway отвечает на HTTP-запросы, Ledger хранит транзакции в памяти. Суммы указаны в копейках, данные не сохраняются после завершения программы.

Запуск Gateway из корня репозитория:

```sh
cd services/gateway
go run .
```

В другом терминале откройте `http://localhost:8080/ping` через `curl` или браузер. Ожидаемый ответ: `pong`, статус `200 OK`. Остановить сервер можно через `Ctrl+C`.

Запуск Ledger из корня репозитория:

```sh
cd services/ledger
go run ./cmd/ledger
```

Ledger выводит `Ledger service started` и запускает пример работы с транзакциями и бюджетами из ДЗ 3.

Проверка логики транзакций из `services/ledger`: `go test .`.

## Домашнее задание 3

[Условие](specifications/homework-03.md) · [Пример бюджетов](services/ledger/budgets.json)

Ledger загружает бюджеты из `budgets.json` в текущей директории, поэтому запускайте его из `services/ledger`, как показано выше. Лимиты в JSON тоже указаны в копейках: `500000` — это 5000 рублей. Бюджет действует на все транзакции категории без разделения по периодам; повторное задание бюджета обновляет лимит. Для категории без бюджета ограничений нет.

В примере бюджет Food — 5000 рублей. Траты на 2000 и 2500 рублей сохраняются, ещё 1000 рублей — отклоняются с сообщением `budget exceeded`. В конце выводятся только две сохранённые транзакции. Ошибки открытия, чтения и разбора файла выводятся в консоль.

Проверить бюджеты, загрузку JSON и транзакции: `go test .` из `services/ledger`.

## Домашнее задание 4

[Условие](specifications/homework-04.md) · [Интерфейс Validatable](services/ledger/validation.go)

Транзакции и бюджеты проверяются методом `Validate()` перед сохранением. Сумма и лимит должны быть положительными, категория — непустой, а у транзакции должна быть задана дата. `SetBudget` теперь возвращает ошибку; при ошибке объект не сохраняется и существующий бюджет не меняется. Если в JSON есть некорректный бюджет, весь файл отклоняется без изменения хранилища.

При запуске Ledger сначала демонстрирует `CheckValid` для обоих типов, затем выполняет прежний пример с бюджетным лимитом. Начиная с ДЗ 5 демонстрация запускается из `cmd/ledger`. Запуск и тесты из `services/ledger`:

```sh
go run ./cmd/ledger
go test ./...
```

## Домашнее задание 5

[Условие](specifications/homework-05.md) · [HTTP API](services/gateway/internal/api/)

Gateway импортирует пакет Ledger через локальный `replace` в `go.mod`. Запуск из корня репозитория:

```sh
cd services/gateway
go run .
```

Отдельный процесс Ledger для API не нужен. Gateway начинает с пустого хранилища в памяти; после перезапуска данные исчезают. Консольная демонстрация Ledger работает отдельно и не заполняет хранилище Gateway.

| Метод | Путь | Результат |
|---|---|---|
| POST | `/api/transactions` | Создание транзакции, `201` |
| GET | `/api/transactions` | Список транзакций, `200` |
| POST | `/api/budgets` | Создание или обновление бюджета, `201` |
| GET | `/api/budgets` | Список бюджетов, `200` |

Суммы и лимиты — целые числа копеек, дата — `YYYY-MM-DD`. Пустые списки возвращаются как `[]`. Ошибки имеют вид `{"error":"описание"}`: некорректные данные — `400`, превышение бюджета — `409`, внутренняя ошибка — `500`. JSON-ответы используют `application/json; charset=utf-8`. Прежний `GET /ping` возвращает текст `pong`. Метод, путь и время обработки каждого запроса выводятся в лог.

Примеры для Git Bash (во втором терминале):

```sh
curl -i http://localhost:8080/api/budgets -H 'Content-Type: application/json' -d '{"category":"Food","limit":500000}'
curl -i http://localhost:8080/api/transactions -H 'Content-Type: application/json' -d '{"amount":45000,"category":"Food","description":"Lunch","date":"2026-11-02"}'
curl -i http://localhost:8080/api/transactions
curl -i http://localhost:8080/api/budgets
```

Для проверки отказа отправьте транзакцию сверх оставшегося лимита — ответ `409`, запись не сохранится:

```sh
curl -i http://localhost:8080/api/transactions -H 'Content-Type: application/json' -d '{"amount":500000,"category":"Food","date":"2026-11-02"}'
```

Проверки: `go test ./...` и `go vet ./...` отдельно из `services/gateway` и `services/ledger`.

## Домашнее задание 6

[Условие](specifications/homework-06.md)

Тесты проверяют валидацию транзакций и бюджетов, бюджетные лимиты, загрузку JSON и HTTP API. Независимые проверки `Validate()` выполняются параллельно. Сценарии с общим хранилищем идут последовательно и очищают его через `ledger.Reset()` до и после выполнения.

Из корня репозитория запустите проверки Ledger:

```sh
cd services/ledger
go test ./... -cover -coverprofile=cover.out
go tool cover -html=cover.out -o cover.html
go tool cover -func=cover.out
```

Затем выполните те же команды для Gateway:

```sh
cd ../gateway
go test ./... -cover -coverprofile=cover.out
go tool cover -html=cover.out -o cover.html
go tool cover -func=cover.out
```

Покрытие по итоговой строке `go tool cover -func` (включая точки входа): **Ledger — 89,4%, Gateway — 90,0%**. Отдельно пакет `ledger` покрыт на 91,2%, `gateway/internal/api` — на 92,0%. Методы `Transaction.Validate()` и `Budget.Validate()` — на 100%.

В каждом модуле созданы `cover.out` и `cover.html`. HTML можно открыть в браузере; он исключён из Git, а `cover.out` можно добавить в коммит. Для проверки независимости тестов от порядка запуска выполните `go test -count=3 -shuffle=on ./...` в каждом модуле.
