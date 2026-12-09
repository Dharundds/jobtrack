.PHONY: dev demo build test vet migrate

dev:
	go run ./cmd/jobtrack

# Fictional data, no Google credentials needed. Run `cd web && npm run build` first.
demo:
	DEMO_MODE=1 DB_PATH=./data/demo.db go run ./cmd/jobtrack

build:
	go build -o bin/jobtrack ./cmd/jobtrack

test:
	go test ./...

vet:
	go vet ./...

migrate:
	goose -dir migrations sqlite3 ./data/jobtrack.db up
