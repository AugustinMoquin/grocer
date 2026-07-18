.PHONY: build run test vet web

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

vet:
	go vet ./...

web:
	cd web && npm run dev
