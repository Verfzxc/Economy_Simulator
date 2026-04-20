# Economy Simulator — Микросервисный каркас (Этап 1)

## Структура проекта

```
Economy_Simulator/
├── .env                          # Конфигурация инфраструктуры
├── docker-compose.yml            # Все сервисы + инфраструктура
├── go.work                       # Go workspace (все модули)
├── Makefile                      # Удобные команды
├── scripts/
│   ├── init-db.sh                # Инициализация БД при старте Postgres
│   └── generate-services.ps1    # Генератор шаблонов
├── shared/                       # Общие пакеты
│   └── pkg/
│       ├── logger/               # zap logger factory
│       ├── postgres/             # Подключение к PostgreSQL
│       ├── redis/                # Подключение к Redis
│       └── rabbitmq/             # Подключение к RabbitMQ
└── services/
    ├── api-gateway/              # :8080 — Proxy ко всем сервисам
    ├── auth-service/             # :8081
    ├── company-service/          # :8082
    ├── inventory-service/        # :8083
    ├── product-service/          # :8084
    ├── factory-service/          # :8085
    ├── market-service/           # :8086
    ├── matching-engine/          # :8087
    ├── transaction-service/      # :8088
    ├── simulation-service/       # :8089
    ├── bot-service/              # :8090
    ├── economy-service/          # :8091
    └── analytics-service/        # :8092
```

### Структура каждого сервиса

```
service-name/
├── Dockerfile
├── go.mod
├── cmd/
│   └── main.go          # Точка входа
├── config/
│   └── config.go        # Конфиг из env-переменных
└── internal/
    ├── app/
    │   └── app.go       # Wiring: PG + Redis + RabbitMQ + Server
    ├── handler/
    │   └── health.go    # GET /health
    └── server/
        └── server.go    # HTTP сервер (Gin)
```

---

## Запуск

### Требования

- Docker Desktop (с поддержкой docker-compose)
- Go 1.22+ (опционально — для разработки без Docker)

### 1. Запуск через Docker Compose

```bash
# Из корня проекта:
docker-compose up --build -d

# Или с Makefile:
make up
```

> Первый запуск занимает несколько минут — скачиваются образы и собираются Go-бинари.

### 2. Проверка здоровья сервисов

```bash
# Через API Gateway (proxy):
curl http://localhost:8080/health

# Напрямую к каждому сервису:
curl http://localhost:8081/health   # auth-service
curl http://localhost:8082/health   # company-service
curl http://localhost:8083/health   # inventory-service
curl http://localhost:8084/health   # product-service
curl http://localhost:8085/health   # factory-service
curl http://localhost:8086/health   # market-service
curl http://localhost:8087/health   # matching-engine
curl http://localhost:8088/health   # transaction-service
curl http://localhost:8089/health   # simulation-service
curl http://localhost:8090/health   # bot-service
curl http://localhost:8091/health   # economy-service
curl http://localhost:8092/health   # analytics-service

# Все сразу (нужен python):
make health
```

### 3. Просмотр управления RabbitMQ

```
http://localhost:15672
login: guest / guest
```

### 4. Остановка

```bash
docker-compose down

# Со сбросом данных:
docker-compose down -v
```

---

## Переменные окружения (.env)

| Переменная          | Значение по умолчанию                      |
|---------------------|--------------------------------------------|
| `DB_HOST`           | `postgres`                                 |
| `DB_PORT`           | `5432`                                     |
| `DB_USER`           | `economy`                                  |
| `DB_PASSWORD`       | `economy_pass`                             |
| `REDIS_HOST`        | `redis`                                    |
| `REDIS_PORT`        | `6379`                                     |
| `RABBITMQ_URL`      | `amqp://guest:guest@rabbitmq:5672/`        |
| `API_GATEWAY_PORT`  | `8080`                                     |
| `AUTH_SERVICE_PORT` | `8081`                                     |
| `...`               | (см. `.env`)                               |

---

## Базы данных

Каждый сервис имеет свою базу данных в одном инстансе PostgreSQL:

| Сервис               | БД                |
|----------------------|-------------------|
| auth-service         | `auth_db`         |
| company-service      | `company_db`      |
| inventory-service    | `inventory_db`    |
| product-service      | `product_db`      |
| factory-service      | `factory_db`      |
| market-service       | `market_db`       |
| matching-engine      | `matching_db`     |
| transaction-service  | `transaction_db`  |
| simulation-service   | `simulation_db`   |
| bot-service          | `bot_db`          |
| economy-service      | `economy_db`      |
| analytics-service    | `analytics_db`    |

> Базы создаются автоматически скриптом `scripts/init-db.sh` при первом старте Postgres.

---

## API Gateway — маршрутизация

| Маршрут              | Upstream                  |
|----------------------|---------------------------|
| `/auth/*`            | `auth-service:8081`       |
| `/companies/*`       | `company-service:8082`    |
| `/inventory/*`       | `inventory-service:8083`  |
| `/products/*`        | `product-service:8084`    |
| `/factories/*`       | `factory-service:8085`    |
| `/market/*`          | `market-service:8086`     |
| `/matching/*`        | `matching-engine:8087`    |
| `/transactions/*`    | `transaction-service:8088`|
| `/simulation/*`      | `simulation-service:8089` |
| `/bots/*`            | `bot-service:8090`        |
| `/economy/*`         | `economy-service:8091`    |
| `/analytics/*`       | `analytics-service:8092`  |

---

## Разработка

### Запуск одного сервиса локально

```bash
# Поднять только инфраструктуру:
docker-compose up -d postgres redis rabbitmq

# Запустить сервис:
cd services/auth-service
DB_HOST=localhost REDIS_HOST=localhost go run ./cmd/...
```

### go mod tidy всех модулей

```bash
make tidy
```

---

## Следующие шаги (Этап 2+)

- [ ] Добавить миграции (golang-migrate)
- [ ] Реализовать gRPC стабы (protobuf)
- [ ] Добавить JWT middleware в auth-service
- [ ] Реализовать бизнес-логику по каждому сервису
- [ ] Добавить Prometheus / Grafana метрики
- [ ] Добавить трассировку (OpenTelemetry)