# Go Pet Shop · v1

Учебный REST API зоомагазина на Go и PostgreSQL 16. Версия v1 поддерживает управление каталогом товаров, регистрацию пользователей и поиск по email.

За основу взят [pavloging/go-pet-shop](https://github.com/pavloging/go-pet-shop). Заказы, оплата и аналитика относятся к следующим версиям. Миграция уже создаёт таблицы для этих операций.

## Быстрый запуск

Понадобится Docker с Compose v2 или новее. Откройте корень распакованного архива или рабочую копию ветки `v1`. При первом запуске создайте файл настроек, если его ещё нет.

```sh
test -f .env || cp .env.example .env
```

Укажите в `.env` собственный `POSTGRES_PASSWORD` до первой инициализации базы. Пароль входит в URL подключения. Подойдёт строка, полученная командой `openssl rand -hex 24`.

```sh
docker compose up -d --build
docker compose logs -f app
```

После сообщения `Starting server on` нажмите Ctrl+C для выхода из просмотра логов. Контейнеры продолжат работу. Compose сам запускает миграции перед стартом API.

```sh
curl -i http://127.0.0.1:8080/health
```

Ожидаемый ответ — HTTP 200 и `{"status":"OK"}`. Для остановки с сохранением данных выполните `docker compose down`.

По умолчанию API слушает на `127.0.0.1:8080`, а PostgreSQL доступен на `127.0.0.1:55432`. Если порты заняты, измените `APP_PORT` и `DB_PORT` в `.env`. Внутри сети Compose приложение обращается к `postgres:5432`.

## API

| Метод | Путь | Результат |
| --- | --- | --- |
| GET | `/health` | Проверка HTTP-сервера |
| GET | `/products` | Все товары в порядке ID |
| GET | `/products/{id}` | Один товар |
| POST | `/products` | Созданный товар и его ID |
| PUT | `/products/{id}` | Замена названия, цены и остатка |
| DELETE | `/products/{id}` | Подтверждение удаления |
| POST | `/users` | Регистрация пользователя с уникальным email |
| GET | `/users` | Все пользователи в порядке ID |
| GET | `/users?email=ann@example.com` | Один пользователь по точному адресу |

При создании и замене товара обязательны непустое название, неотрицательная цена и целочисленный остаток от нуля. Цена передаётся числом в обычной десятичной записи, например `12.50`. Тип `pgtype.Numeric` сохраняет точность PostgreSQL `NUMERIC`.

### Примеры запросов

```sh
base=http://127.0.0.1:8080
curl -i -H 'Content-Type: application/json' -d '{"name":"Миска","price":299.90,"stock":5}' "$base/products"
curl -i "$base/products"
curl -i -H 'Content-Type: application/json' -d '{"name":"Анна","email":"ann@example.com"}' "$base/users"
curl -i -G --data-urlencode 'email=ann@example.com' "$base/users"
```

Создание возвращает `201`, остальные успешные операции — `200`. Некорректные данные и повторная регистрация email возвращают `400`, отсутствующая запись — `404`, внутренняя ошибка — `500`. Пустые списки возвращаются как `[]`.

## Разработка на Go

Для локального запуска нужны Go 1.24 или новее, Task 3 и Docker Compose. Подготовьте `.env` по инструкции выше. Если приложение уже работает в Docker, сначала освободите порт командой `docker compose stop app`.

```sh
docker compose up -d --wait postgres
go mod download
task migrate
go run ./cmd/app
```

Локальный сервер использует `config/local.yaml`, контейнер — `config/dev.yaml`. Переменная `APP_PORT` управляет только внешним портом Docker. Приложение проверяет доступность БД через `Ping` при запуске. Для настройки тайм-аута подключения и каждой операции хранилища задайте `DB_TIMEOUT`, например `10s`.

### Проверки

| Команда | Что проверяет |
| --- | --- |
| `go test -count=1 ./...` | Юнит-тесты без кеша |
| `go test -race ./...` | Гонки данных |
| `go vet ./...` | Статический анализ Go |
| `task linter` | Правила проекта с golangci-lint 2.x |
| `task integration` | Миграции и операции хранилища на временной PostgreSQL 16 |

Для интеграционных тестов нужны Docker, POSIX shell, OpenSSL и Go с поддержкой `-race`. Скрипт создаёт отдельный контейнер со случайным портом на 127.0.0.1 и останавливает его при выходе. Не задавайте `TEST_DATABASE_URL` для рабочей базы. Тесты записывают данные и рассчитаны на пустую базу `petshop_test`.

## Структура

- [cmd/app](cmd/app) — запуск сервера и маршруты.
- [cmd/migrator](cmd/migrator) и [migrations](migrations) — миграции PostgreSQL.
- [internal/handlers](internal/handlers) — обработчики HTTP и проверка данных.
- [internal/storage/postgres](internal/storage/postgres) — SQL и интеграционные тесты.
- [internal/models](internal/models) — модели данных.

API предназначен для локального обучения. В v1 нет авторизации, а список пользователей содержит email. Используйте вымышленные данные и оставляйте порты доступными только локально.
