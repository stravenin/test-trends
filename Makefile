.PHONY: fmt test vet check tidy run compose-up compose-down

fmt:
	go fmt ./...

test:
	go test ./...

vet:
	go vet ./...

check: fmt test vet

tidy:
	go mod tidy

run:
	go run ./cmd/trends-service

compose-up:
	docker compose up --build

compose-down:
	docker compose down
