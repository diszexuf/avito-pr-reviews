.PHONY: generate-api generate clean-api build run lint docker-up docker-down docker-build clean help

clean-api:
	rm -f internal/api/api.gen.go

generate-api:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.5.1 \
		--config=./tools/oapi-codegen.yml \
		openapi.yml

generate: generate-api

build:
	go build -o bin/pr-review-service ./cmd/pr-review-service

run: build
	./bin/pr-review-service

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

docker-build:
	docker-compose up --build -d

clean: clean-api
	rm -rf bin/

lint:
	golangci-lint run

help:
	@echo "Команды:"
	@echo "  make build          - сборка проекта"
	@echo "  make run            - запуск проекта"
	@echo "  make test           - запуск тестов"
	@echo "  make lint           - запуск линтера"
	@echo "  make docker-up      - запуск через docker compose"
	@echo "  make docker-down    - остановка docker compose"
	@echo "  make docker-build   - пересборка и запуск docker compose"
	@echo "  make generate       - генерация api"
	@echo "  make clean          - очистка артефактов сборки"
	@echo "  make help           - показать справку"