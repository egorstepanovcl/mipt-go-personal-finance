# Система аналитики личных трат

Егор Степанов · МФТИ · [Задания по Go и нереляционным базам данных](specifications/)

[Пример в Google Таблицах](https://docs.google.com/spreadsheets/d/1DkP-mQ1MFml1l3XqxQRmXwEc6Cn6S2B5egRiuIaZafs/edit?gid=1043987923#gid=1043987923) · [Демонстрация](#демонстрация) · [OpenAPI](openapi.yaml) · [gRPC](proto/ledger/v1/ledger.proto) · [Google Apps Script](sheets/Code.gs)

Gateway принимает HTTP-запросы и по gRPC обращается к Auth и Ledger. Auth регистрирует пользователей, хранит хеши паролей bcrypt в PostgreSQL и выдаёт JWT на час. Ledger проверяет лимиты, сохраняет расходы и бюджеты в PostgreSQL и кеширует чтение в Redis.

**Все приглашённые пользователи работают с одной книгой расходов.** Код регистрации даёт доступ ко всем записям.

## Демонстрация

В Google Таблицах задаём лимит на спорт в 3 000 ₽, добавляем расход на каток и прокат коньков в 1 200 ₽ и обновляем отчёт. В строке расхода появляется ID 28, а в отчёте — 40% использованного лимита.

![Запись работы в Google Таблицах — сохранение бюджета, добавление расхода и обновление отчёта](docs/demo/demo.gif)

В [примере за декабрь 2026 года](https://docs.google.com/spreadsheets/d/1DkP-mQ1MFml1l3XqxQRmXwEc6Cn6S2B5egRiuIaZafs/edit?gid=1043987923#gid=1043987923) собраны 28 учебных операций по девяти категориям. Суммы в таблице указаны в копейках.

| Сумма лимитов | Расходы | Остаток |
|---:|---:|---:|
| 49 500 ₽ | 37 490 ₽ | 12 010 ₽ |

**Бюджеты.** Лимит задаётся отдельно для каждой категории. Например, на продукты выделено 16 000 ₽, на транспорт — 5 000 ₽.

![Лимиты по девяти категориям](docs/demo/budget.jpg)

**Расходы.** Каждая строка содержит дату, категорию, сумму и описание покупки. В столбце E указан ID записи в PostgreSQL.

![28 операций за декабрь с идентификаторами от 1 до 28](docs/demo/expense.jpg)

**Отчёт.** Больше всего потрачено на продукты — 13 600 ₽, или 85% лимита. Ближе всего к лимиту категория «Кафе». Четыре покупки обошлись в 950 ₽ из 1 000 ₽. Следующий расход свыше 50 ₽ в этой категории будет отклонён.

![Сводка Ledger за декабрь по девяти категориям](docs/demo/report.jpg)

**Кеш Redis.** В [журнале Ledger](docs/demo/ledger.txt) видны четыре запроса отчёта за декабрь 2026 года. При первом запросе Ledger рассчитывает отчёт для версии `v2` (`cache miss`), при повторном — возвращает его из кеша (`cache hit`). После добавления расхода версия меняется на `v3`. Следующий запрос сразу получает пересчитанный отчёт, а четвёртый — его копию из кеша.

![Журнал Ledger — cache miss и cache hit для версий v2 и v3 одного отчёта](docs/demo/cache.jpg)

## Запуск

Нужны Docker Compose и два независимых секрета. При первом запуске создайте файл `.env` по [образцу](.env.example). Команды рассчитаны на Bash с OpenSSL, в том числе Git Bash на Windows. Если файл `.env` уже есть, пропустите его создание.

```sh
sed 's/\r$//' .env.example | sed "s/^JWT_SECRET=$/JWT_SECRET=$(openssl rand -hex 32)/; s/^REGISTRATION_CODE=$/REGISTRATION_CODE=$(openssl rand -hex 24)/" > .env
docker compose up -d --build --wait
curl http://localhost:8080/ping
curl http://localhost:8080/ready
```

При ручной настройке задайте случайный `JWT_SECRET` длиной от 32 байт и непустой `REGISTRATION_CODE`. Не публикуйте файл `.env`. В Compose сервис migrate применяет миграции Goose до запуска Ledger и Auth. Успешный запуск даёт ответы `pong` и `ready`. Команда `docker compose down` останавливает сервисы и сохраняет том PostgreSQL.

## API

Для примера нужен jq. В Windows его можно установить командой `winget install jqlang.jq`. Пароль должен занимать от 8 до 72 байт.

```sh
base=http://localhost:8080
read -rs -p 'Пароль: ' password
credentials=$(jq -nc --arg p "$password" '{login:"demo",password:$p}')
```

При первом запуске зарегистрируйте пользователя `demo`. Для повторного входа пропустите этот блок.

```sh
invite=$(sed -n 's/^REGISTRATION_CODE=//p' .env | tr -d '\r')
curl -sS "$base/auth/register" -H 'Content-Type: application/json' \
  -d "$(echo "$credentials" | jq --arg i "$invite" '. + {invite:$i}')"
```

Получите JWT в том же терминале. Функция `api` добавляет токен к запросам.

```sh
token=$(curl -fsS "$base/auth/login" -H 'Content-Type: application/json' -d "$credentials" | jq -er .token)
api() { curl -sS -H "Authorization: Bearer $token" "$@"; }
```

Пример записи и чтения в том же терминале

```sh
api "$base/api/budgets" -H 'Content-Type: application/json' -d '{"category":"Food","limit":10000}'
api "$base/api/transactions" -H 'Content-Type: application/json' \
  -d '{"category":"Food","amount":2500,"description":"Обед","date":"2026-11-10"}'
api "$base/api/budgets"
api "$base/api/transactions"
api "$base/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

Все суммы в копейках. Повторный POST бюджета обновляет лимит категории. При записи проверяется сумма за всё время под блокировкой категории в транзакции PostgreSQL. Превышение даёт `409` без вставки. Отчёт включает обе границы периода. Поле `budget_percent` показывает долю лимита, потраченную за период, и отсутствует у категорий без бюджета.

Ошибки API имеют вид `{"error":"budget exceeded"}`. Неверные данные дают `400`, отсутствие действительного JWT — `401`, ошибка сервиса — `500`, таймаут — `504`. По умолчанию `REQUEST_TIMEOUT=2s`.

### CSV и пакетный импорт

```sh
api "$base/api/transactions/export.csv" -o transactions.csv
printf 'amount,category,description,date\n500,Food,Чай,2026-11-11\n0,Food,Ошибка,2026-11-12\n' > sample.csv
api "$base/api/transactions/import.csv" -H 'Content-Type: text/csv' --data-binary @sample.csv
api "$base/api/transactions/bulk?workers=4" -H 'Content-Type: application/json' \
  -d '[{"category":"Food","amount":100,"date":"2026-11-12"}]'
```

Gateway разбирает CSV и передаёт записи в Ledger по gRPC. Лимит тела запроса — 1 МиБ. CSV должен быть в UTF-8 с заголовком из примера. Неверный формат файла даёт `400`. Ошибки значений возвращаются в `errors` вместе с индексом записи от нуля без заголовка. В примере CSV ожидаются `accepted: 1` и `rejected: 1`. При отмене уже принятые расходы сохраняются. Пул использует от 1 до 32 обработчиков, по умолчанию 4.

## Google Таблицы

### Публичный адрес Gateway

Google Apps Script обращается к Gateway из сети Google. Если у приложения уже есть публичный HTTPS-адрес, переходите к [подключению таблицы](#подключение-таблицы).

Для локального запуска поднимите Compose и получите JWT по инструкции в разделе [API](#api). В отдельном терминале из корня проекта запустите ngrok. На запрос пароля вставьте [Authtoken из личного кабинета ngrok](https://dashboard.ngrok.com/get-started/your-authtoken). Ввод скрыт.

```sh
read -rs -p 'Ngrok Authtoken: ' NGROK_AUTHTOKEN
export NGROK_AUTHTOKEN
docker run --rm --network "container:$(docker compose ps -q gateway)" \
  -e NGROK_AUTHTOKEN ngrok/ngrok:latest http 8080
```

Оставьте этот терминал открытым, даже если в нём нет вывода. Туннель открывает доступ ко всему HTTP API, включая регистрацию и вход. Для остановки нажмите Ctrl+C.

В первом терминале получите HTTPS-адрес из локального API ngrok. Последняя команда должна вернуть `pong`.

```sh
url=$(docker compose exec -T gateway wget -qO- http://127.0.0.1:4040/api/tunnels \
  | jq -r '.tunnels[].public_url | select(startswith("https://"))')
echo "$url"
curl -fsS -H 'ngrok-skip-browser-warning: 1' "$url/ping"
```

### Подключение таблицы

1. Создайте [Google Таблицу](https://sheets.new). В меню «Расширения → Apps Script» замените содержимое файла [кодом из Code.gs](sheets/Code.gs), сохраните проект и перезагрузите вкладку таблицы.
2. Выберите «Финансы → Подключить API». При первом запуске разрешите скрипту обращаться к таблице и внешнему API.
3. Введите публичный HTTPS-адрес без `/api` и `/ping`. Во втором окне вставьте JWT из `/auth/login` без префикса `Bearer`. В Git Bash на Windows скопировать JWT можно командой `printf '%s' "$token" | clip.exe` в терминале, где выполнялся вход.
4. Сообщение «API подключён» означает, что Gateway вернул список бюджетов. Адрес и JWT сохраняются в свойствах пользователя. Если вместо JSON приходит HTML со статусом 200, убедитесь, что в Apps Script есть заголовок `ngrok-skip-browser-warning` из [Code.gs](sheets/Code.gs).
5. Нажмите «Финансы → Создать листы». Скрипт добавит листы «Бюджеты», «Расходы» и «Отчёт». Существующие листы с такими именами останутся без изменений.

### Пример расхода на пустой базе

Все действия доступны в меню «Финансы». В примере используются копейки.

| Лист | Действие | Результат |
|---|---|---|
| Бюджеты | Выберите A2 и нажмите «Сохранить бюджет» | Лимит категории «Кафе» составит 100 000 |
| Расходы | Выберите A2 и нажмите «Добавить расход» | В E2 появится ID расхода на 25 000 |
| Отчёт | Нажмите «Обновить отчёт» | За период из A2:B2 на пустой до примера базе появятся «Кафе», 25 000 и 25% лимита |

Строка с ID защищена от повторной отправки. Для нового расхода заполните следующую строку, оставив столбец E пустым. Расход на 80 000 в той же категории превысит остаток лимита 75 000. Gateway вернёт `budget exceeded`, ячейка ID останется пустой.

После добавления расхода или изменения лимита можно сразу обновить отчёт. При истечении JWT повторите вход и подключение. После перезапуска временного туннеля укажите новый адрес через «Подключить API».

## Redis

Ledger работает без Redis. Если Redis не отвечает, Ledger читает данные из PostgreSQL и пробует обратиться к кешу при следующем запросе. Проверка лимита всегда выполняется в PostgreSQL.

| Данные | Ключ | TTL |
| --- | --- | --- |
| Отчёт | `report:summary:v<версия>:<from>:<to>` | 30 с |
| Бюджеты | `budgets:all:v<версия>` | 15 с |

Версии хранятся в PostgreSQL в таблице `cache_versions`. Новый расход увеличивает версию отчётов, изменение лимита — обе версии. Запись и смена версий проходят в одной транзакции. Все экземпляры Ledger читают текущую версию перед обращением к Redis. После коммита Ledger удаляет старый ключ бюджетов. Даже если параллельный запрос запишет в него прежний список, новые запросы уже используют другую версию.

Подключение задают `REDIS_ADDR`, `REDIS_DB` и `REDIS_PASSWORD`. В Compose адрес задаёт `LEDGER_REDIS_ADDR`. По умолчанию `REDIS_TIMEOUT=100ms` ограничивает время каждой операции с Redis. Повторные попытки внутри команды отключены.

Метрики Prometheus доступны на [127.0.0.1:9090/metrics](http://127.0.0.1:9090/metrics). В Compose порт на хосте задаёт `METRICS_PORT`. Для каждого кеша (`budgets`, `reports`) Ledger публикует два счётчика.

- `ledger_cache_requests_total` с результатом `hit` или `miss`.
- `ledger_cache_errors_total` с операцией `read`, `write` или `invalidate`.

После входа в той же оболочке выполните запросы дважды:

```sh
api localhost:8080/api/budgets
api localhost:8080/api/budgets
api 'localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30'
api 'localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30'
docker compose logs ledger
curl -fsS http://127.0.0.1:9090/metrics
version() {
  docker compose exec -T db psql -U postgres -d cashapp -Atc "SELECT version FROM cache_versions WHERE name='$1'"
}
docker compose exec -T redis redis-cli TTL "budgets:all:v$(version budgets)"
docker compose exec -T redis redis-cli TTL "report:summary:v$(version reports):2026-11-01:2026-11-30"
```

При первом обращении к пустому кешу в логах появится `cache miss`, при повторном до истечения TTL — `cache hit`. Команды используют стандартные настройки Compose. Для другой базы Redis добавьте `-n <номер>` после `redis-cli`.

## Тесты

Для полного запуска нужен Docker. Testcontainers поднимает отдельные PostgreSQL и Redis и удаляет их после теста. Для запуска без Docker используйте `go test -short ./...`.

Выполните отдельно из `services/ledger` и `services/gateway`:

```sh
go test ./... -cover -coverprofile=cover.out
go vet ./...
go tool cover -html=cover.out -o cover.html
```

Текущее покрытие показывает `go tool cover -func=cover.out`.

Для проверки работающего контейнера экспортируйте `REGISTRATION_CODE` из .env и задайте `CONTAINER_TEST_URL=http://localhost:8080` и выполните из `services/gateway` команду `go test -count=1 -run TestContainerAPI -v ./internal/api`. Используйте отдельный тестовый стенд: проверка сохраняет бюджеты и транзакции.

Отдельный запуск интеграционного теста из `services/gateway`

```sh
go test -count=1 -run TestPostgresAndRedis -v ./internal/api
```

Тест проверяет миграции, API, лимиты, TTL, обновление данных между двумя экземплярами Ledger, метрики, недоступность Redis и задержки при `CLIENT PAUSE`.

Проверка гонок без интеграционных тестов в Linux-контейнере из корня проекта

```sh
docker run --rm -v "$PWD:/src:ro" -w /src golang:1.27-alpine sh scripts/race.sh
```

## Архитектура

- `ledger/domain` — сущности, валидация и контракты репозиториев.
- `ledger/service` — интерфейс приложения и бизнес-правила; зависит только от домена.
- `ledger/internal/repository/pg` — SQL и транзакции PostgreSQL.
- `ledger.New(ctx)` — фабрика: подключает PostgreSQL и Redis, собирает сервис и возвращает функцию закрытия ресурсов.
- `gateway/internal/api` — DTO и HTTP-обработчики, получающие сервис через `NewHandler(service)`.

Gateway использует доменные типы как внутренний контракт адаптера, но все финансовые операции выполняются через локальный сгенерированный gRPC-клиент. Фабрика и бизнес-логика запускаются только в Ledger.

## Пример командной строки

Отдельная программа выводит имя пользователя, аргументы и версию Go:

```sh
cd exercises/homework-01
go run . first "two words" --demo
```
