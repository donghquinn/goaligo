.PHONY: all fmt vet lint test cover vuln

all: fmt vet lint test

fmt:
	gofmt -s -w .

vet:
	go vet ./...

lint:
	golangci-lint run

test:
	go test -race -count=1 ./...

cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

vuln:
	govulncheck ./...
