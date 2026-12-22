APP_NAME := gorest
MAIN_PATH := ./cmd/api

.PHONY: run build test tidy clean migrate-up migrate-down


run:
	-go run $(MAIN_PATH)

migrate-up:
	-go run ./cmd/migrate up

migrate-down:
	-go run ./cmd/migrate down

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/$(APP_NAME) $(MAIN_PATH)


test:
	go test -v -race ./...


tidy:
	go mod tidy


clean:
	rm -rf bin/