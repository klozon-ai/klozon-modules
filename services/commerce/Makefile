.PHONY: build test
build:
	go build -o bin/klz-shop ./cmd/klz-shop

test:
	go vet ./...
	go test -race -count=1 ./...
