
PROTO_DIR := api

THIRD_PARTY_DIR := third_party

GEN_DIR := internal/generated

OPENAPI_DIR := api

PROTO_FILES := api/go_load.proto

WIRE_DIR := internal/wiring

.PHONY: proto check wire migrate-up migrate-down migrate-version

check:
	gofmt -l .
	go vet ./...

# Load environment variables
include .env

# Database connection URL
DB_URL := mysql://$(strip $(MYSQL_USER)):$(strip $(MYSQL_PASSWORD))@tcp(127.0.0.1:$(strip $(MYSQL_PORT)))/$(strip $(MYSQL_DATABASE))

migrate-up:
	@migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	@migrate -path migrations -database "$(DB_URL)" down 1

migrate-version:
	@migrate -path migrations -database "$(DB_URL)" version
