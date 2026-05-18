# Room Booking Service

Сервис бронирования переговорок. Написан на Go, работает с PostgreSQL.

### Основной функционал
- Эндпоинт `/dummyLogin`
- Система формирует слоты по расписанию с фиксированной длительностью 30 минут.
- Пользователь просматривает доступные слоты, создаёт и отменяет брони.
- Слоты генерируются в момент создания расписания (`POST /rooms/{roomId}/schedule/create`)
- Отмена брони идемпотентна: повторный вызов возвращает `200` с актуальным состоянием.
- Нельзя создать бронь на слот в прошлом — возвращается `400`.
- `GET /bookings/my` возвращает только брони на будущие слоты.
- Администратор не может создавать брони.
- Все даты и время хранятся и передаются в UTC.
- JWT-авторизация: `user_id` и `role` в токене. При создании брони `user_id` берётся из токена.
- `GET /_info` возвращает `200` на любой запрос.
- Реализованы все эндпоинты в соответствии с `api.yaml`.
- Покрытие тестами: **69.8%**.
- E2E-тест: создание переговорки -> расписание -> бронь пользователем.
- E2E-тест: отмена брони пользователем.
- Реализованы `/register` и `/login` с выдачей JWT и хешированием пароля (bcrypt).

### Фичи
- Невозможность забронировать слоты одновременно двумя пользователями.
  При конкурентных запросах оба могут пройти проверку на существование записи
  до того, как кто-то успел сделать вставку.
    - Бронирование слота: `SELECT ... FOR UPDATE` на строку слота внутри транзакции -
      второй конкурентный запрос блокируется до завершения первого.
- Неделимое создание слотов при создании расписания
    - Создание расписания: проверка и insert выполняются внутри одной транзакции.

## Стек

- Go
- PostgreSQL
- Docker / Docker Compose
- Loki
- Promtail
- Grafana
- Kubernetes / Minikube
- Bash scripts

```text
.
├── cmd/
│   ├── server/                 # точка входа основного приложения
│   └── seed/                   # наполнение БД тестовыми данными
├── internal/
│   ├── api/                    # сгенерированный код API
│   ├── config/                 # чтение конфигурации
│   ├── domain/                 # доменные модели
│   ├── http/                   # router, handlers, middleware
│   ├── infrastructure/         # PostgreSQL, транзакции, реализации репозиториев
│   ├── mocks/                  # моки для тестов
│   ├── repository/             # интерфейсы репозиториев
│   └── usecase/                # бизнес-логика
├── tests/
│   ├── e2e/                    # e2e-тесты
│   └── unit/                   # unit-тесты
├── migrations/                 # SQL-миграции
├── config/
│   ├── grafana/                # provisioning Grafana
│   ├── loki/                   # конфигурация Loki
│   └── promtail/               # конфигурация Promtail
├── k8s/                        # Kubernetes-манифесты для Minikube
├── scripts/
│   ├── build.sh                # сборка Docker-образа
│   ├── run-compose.sh          # запуск через Docker Compose
│   └── deploy-minikube.sh      # деплой в Minikube
├── api.yaml                    # OpenAPI-спецификация
├── docker-compose.yaml         # локальный запуск приложения и инфраструктуры
├── Dockerfile                  # multistage-сборка приложения
├── Makefile                    # удобные команды запуска
└── README.md
```

## Multistage-сборка

Приложение собирается через multistage `Dockerfile`:

1. На первом этапе используется Go-образ, скачиваются зависимости и собирается бинарный файл.
2. На втором этапе используется лёгкий Alpine-образ, куда копируется только готовый бинарник и миграции.

Так финальный образ получается меньше и не содержит лишних инструментов сборки.

## Быстрый запуск через Docker Compose

Собрать и запустить приложение вместе с PostgreSQL, Loki, Promtail и Grafana:

```bash
make compose-up TAG=local
```

После запуска приложение будет доступно по адресу:

```text
http://localhost:8080
```

Grafana будет доступна по адресу:

```text
http://localhost:3000
```

Проверить приложение:

```bash
curl http://localhost:8080/_info
```

Проверить, что Loki доступен:

```bash
curl http://localhost:3100/loki/api/v1/labels
```

Остановить контейнеры:

```bash
make compose-down
```

Остановить контейнеры и удалить volumes:

```bash
make compose-clean
```

Посмотреть логи контейнеров:

```bash
make compose-logs
```

## Сборка Docker-образа

Собрать образ с тегом `local`:

```bash
make build TAG=local
```

Собрать образ с другим тегом:

```bash
make build TAG=v1
```
## Логирование

В проекте используется связка:

```text
Room Booking Service -> Docker logs / Kubernetes pod logs -> Promtail -> Loki -> Grafana
```

Promtail собирает логи приложения и отправляет их в Loki. Grafana подключается к Loki как к datasource и позволяет смотреть логи через Explore.

## Просмотр логов в Grafana

```text
http://localhost:3000->Explore->Loki->LogQL-запрос для Docker Compose: {compose_service="app"}
```
## Makefile-команды

Основной тег образа задаётся переменной `TAG`:

```bash
make build TAG=v1
make compose-up TAG=v1
make k8s-deploy TAG=v1
```

По умолчанию используется:

```text
TAG=local
```

Посмотреть список команд:

```bash
make help
```

### Docker Compose

| Команда | Описание |
|---|---|
| `make build TAG=local` | Собрать Docker-образ приложения |
| `make compose-up TAG=local` | Запустить приложение и инфраструктуру через Docker Compose |
| `make compose-down` | Остановить Docker Compose |
| `make compose-clean` | Остановить Docker Compose и удалить volumes |
| `make compose-logs` | Смотреть логи контейнеров `app`, `promtail`, `loki`, `grafana` |

### Minikube / Kubernetes

| Команда | Описание |
|---|---|
| `make k8s-deploy TAG=local` | Развернуть приложение в Minikube |
| `make k8s-status` | Показать namespace, pods и services |
| `make k8s-app-forward` | Пробросить приложение на `localhost:8080` |
| `make k8s-grafana-forward` | Пробросить Grafana на `localhost:3000` |
| `make k8s-loki-forward` | Пробросить Loki на `localhost:3101` |
| `make k8s-generate-log` | Вызвать `/_info` и сгенерировать лог приложения |
| `make k8s-loki-labels` | Проверить labels в Loki |
| `make k8s-app-logs` | Посмотреть логи приложения в Kubernetes |
| `make k8s-promtail-logs` | Посмотреть логи Promtail в Kubernetes |

## Общая картина приложения
![01-compose-ps.png](screenshots/01-compose-ps.png)
### Контейнеры
![02-app-info.png](screenshots/02-app-info.png)
### Доступность Loki
![03-loki-labels.png](screenshots/03-loki-labels.png)
### Логи в Grafana
![04-grafana-logs.png](screenshots/04-grafana-logs.png)
### namespace в Minikube
![05-k8s-namespace.png](screenshots/05-k8s-namespace.png)
### pod-ы в Minikube
![06-k8s-pods.png](screenshots/06-k8s-pods.png)
### service-ы в Minikube
![07-k8s-services.png](screenshots/07-k8s-services.png)
### Логи в k8s
![08-k8s-logs.png](screenshots/08-k8s-logs.png)