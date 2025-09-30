build:
	@go build -o bin/api cmd/main.go

test:
	@go test -v ./..

run:
	@./bin/api

dev:
	@go run cmd/main.go

start:
	@make build; make run