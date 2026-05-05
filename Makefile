.PHONY: up down seed test coverage

# Запуск проекта со всеми зависимостями
up:
	docker compose up --build

# Остановка
down:
	docker compose down

# Остановка с удалением volumes
clean:
	docker compose down -v

# Наполнение БД тестовыми данными
seed:
	go run ./cmd/seed/main.go

# Тесты
test:
	go test ./...

# Покрытие
coverage:
	go test ./... -coverprofile=coverage.out -coverpkg=./internal/usecase/...,./internal/http/...,./internal/infrastructure/...
	go tool cover -func=coverage.out | grep total
