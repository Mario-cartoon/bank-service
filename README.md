# Bank API

REST API для банковского сервиса на Go 1.23+ с PostgreSQL, JWT-аутентификацией, логированием через logrus и базовой интеграцией с внешними сервисами.

## Архитектура

- `cmd/api` - точка входа и запуск HTTP-сервера.
- `internal/config` - загрузка конфигурации из переменных окружения.
- `internal/models` - модели домена и JSON-представления.
- `internal/repository` - SQL-репозитории для PostgreSQL.
- `internal/service` - бизнес-логика.
- `internal/handler` - HTTP-обработчики.
- `internal/router` - маршрутизация.
- `internal/middleware` - JWT middleware.
- `internal/integration` - интеграции с ЦБ РФ и SMTP.
- `internal/security` - bcrypt, HMAC, генерация карт по Luhn.
- `internal/scheduler` - фоновая обработка кредитных платежей.
- `migrations/001_init.sql` - начальная схема БД.

## Возможности

Реализованы или заложены основные сценарии:

- регистрация пользователя с проверкой уникальности email и username;
- вход по email или username;
- выдача JWT токена на 24 часа;
- создание банковского счета;
- просмотр счетов пользователя;
- пополнение счета;
- переводы между счетами;
- выпуск виртуальной карты;
- просмотр карт владельца;
- оформление кредита с расчетом аннуитетного платежа;
- получение графика платежей;
- прогноз баланса на N дней;
- базовая финансовая аналитика;
- фоновый шедулер для просроченных платежей;
- хранение данных в PostgreSQL.

## Быстрый запуск

Самый простой способ протестировать проект, также был создан мейкфайл это я эксперементировала:

```bash
docker compose up --build
```

Это поднимет:

- PostgreSQL 17;
- API контейнер;
- и применит миграцию `migrations/001_init.sql` при первом старте базы.

После запуска:

- API доступно на `http://localhost:8080`
- PostgreSQL доступен на `localhost:5432`

Для быстрого теста можно использовать значения, уже заданные в `docker-compose.yml`.

## Как протестировать

Сначала проверь, что контейнеры поднялись:

```bash
docker compose ps
```

Потом можно дернуть API, например:

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","password":"password123"}'
```

Далее логин:

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"login":"test@example.com","password":"password123"}'
```

## Доступные эндпоинты

### Публичные

- `POST /register` - регистрация.
- `POST /login` - аутентификация.

### Защищенные

Для всех запросов нужен заголовок:

```bash
Authorization: Bearer <jwt-token>
```

Эндпоинты:

- `POST /accounts` - создать счет.
- `GET /accounts` - список счетов пользователя.
- `POST /accounts/topup` - пополнить счет.
- `POST /cards` - выпустить карту.
- `GET /cards` - список карт пользователя.
- `POST /transfer` - перевод средств.
- `POST /credits` - оформить кредит.
- `GET /credits/{creditId}/schedule` - график платежей.
- `GET /analytics` - финансовая аналитика.
- `GET /accounts/{accountId}/predict?days=N` - прогноз баланса.

## Модели данных

### `User`

Файл: `internal/models/models.go`

Поля:

- `ID`
- `Email`
- `Username`
- `PasswordHash`
- `CreatedAt`

Назначение:

- хранение пользователя;
- пароль хранится только в виде bcrypt-хеша.

### `Account`

Поля:

- `ID`
- `UserID`
- `Currency`
- `Balance`
- `Status`
- `CreatedAt`

Назначение:

- банковский счет пользователя;
- поддерживается только `RUB`.

### `Card`

Поля:

- `ID`
- `UserID`
- `AccountID`
- `EncryptedNumber`
- `EncryptedExpiry`
- `CVVHash`
- `NumberHMAC`
- `ExpiryHMAC`
- `Last4`
- `CreatedAt`
- `NumberPlaintext`
- `ExpiryPlaintext`

Назначение:

- виртуальная карта;
- номер и срок действия хранятся в зашифрованном виде;
- CVV хешируется;
- HMAC используется для проверки целостности;
- при просмотре владельцу может возвращаться расшифрованное значение.

### `Transaction`

Поля:

- `ID`
- `UserID`
- `FromAccount`
- `ToAccount`
- `Kind`
- `Amount`
- `Currency`
- `Status`
- `Comment`
- `CreatedAt`

Назначение:

- журнал операций по счетам, переводам, пополнениям и другим движениям средств.

### `Credit`

Поля:

- `ID`
- `UserID`
- `AccountID`
- `Principal`
- `Rate`
- `TermMonths`
- `MonthlyPayment`
- `Status`
- `CreatedAt`

Назначение:

- кредитный договор;
- расчет ежемесячного аннуитетного платежа.

### `PaymentSchedule`

Поля:

- `ID`
- `CreditID`
- `DueDate`
- `Amount`
- `Penalty`
- `Status`
- `PaidAt`

Назначение:

- график платежей по кредиту;
- используется шедулером для автосписаний и учета просрочек.

### `Analytics`

Поля:

- `IncomeMonth`
- `ExpenseMonth`
- `CreditBurden`
- `PredictedBalance`

Назначение:

- агрегированная финансовая аналитика для клиента.

### `BalanceForecastPoint`

Поля:

- `Day`
- `Balance`

Назначение:

- точка прогноза баланса на определенный день.

## Архитектура слоев

### Models

Содержат структуры данных, привязанные к таблицам БД и JSON-ответам.

### Repositories

Отвечают за SQL-запросы и работу с PostgreSQL.

Задачи:

- параметризованные запросы;
- CRUD-операции;
- работа с транзакциями;
- обработка `sql.ErrNoRows`.

### Services

Содержат бизнес-логику:

- проверку прав доступа;
- расчет платежей;
- генерацию карты;
- прогноз баланса;
- аналитику;
- обработку кредитных платежей.

### Handlers

Принимают HTTP-запросы, валидируют входные данные, вызывают сервисы и возвращают JSON-ответы.

### Middleware

JWT middleware:

- проверяет токен;
- извлекает `user_id`;
- блокирует неавторизованные запросы.

### Router

Разделяет публичные и защищенные маршруты.

### Integration

Подготовлены клиенты:

- для SOAP-запросов в ЦБ РФ;
- для отправки email через SMTP.

### Scheduler

Фоновый процесс для проверки просроченных платежей каждые 12 часов.

## Безопасность

В проекте заложены следующие меры:

- `bcrypt` для паролей;
- `JWT` для аутентификации;
- `HMAC-SHA256` для контроля целостности карточных данных;
- подготовка к PGP-шифрованию карт;
- проверка прав доступа к объектам пользователя;
- параметризованные SQL-запросы.

## Структура БД

В миграции созданы таблицы:

- `users`
- `accounts`
- `cards`
- `transactions`
- `credits`
- `payment_schedules`

Также включено расширение:

- `pgcrypto`
