APP_NAME=users
DB_URL=postgres://user:password@localhost:5432/users_db?sslmode=disable
MIGRATIONS_DIR=db/migrations

.PHONY: run
run:
	go run ./cmd/app

.PHONY: jwt
jwt:
	export JWT_SECRET=supersecret && export JWT_ISSUER=users-rewards && go run ./cmd/jwtgen

.PHONY: migrate-up
migrate-up:
	goose -v -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up

.PHONY: migrate-down
migrate-down:
	goose -v -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down

.PHONY: migrate-status
migrate-status:
	goose -v -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" status

.PHONY: migrate-reset
migrate-reset:
	goose -v -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" reset

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=<migration_name>"; exit 1; fi
	goose create $(name) sql -dir $(MIGRATIONS_DIR)

.PHONY: docker-up
docker-up:
	docker compose up --build

.PHONY: docker-down
docker-down:
	docker compose down --volumes

.PHONY: docker-logs
docker-logs:
	docker compose logs -f

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: test
test:
	go test ./... -v