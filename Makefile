.PHONY: proto migrate sqlc run

PROTO_FILES := $(shell find proto -name '*.proto')
DB_MIGRATIONS := db/migrations

proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto

migrate-up:
	migrate -path $(DB_MIGRATIONS) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(DB_MIGRATIONS) -database "$(DATABASE_URL)" down

sqlc:
	sqlc generate

run:
	go run ./cmd/server
