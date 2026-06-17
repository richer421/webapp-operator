.PHONY: build test vet tidy run

build:
	go build ./...

test:
	go test ./... -count=1

vet:
	go vet ./...

tidy:
	go mod tidy

run:
	go run ./cmd
