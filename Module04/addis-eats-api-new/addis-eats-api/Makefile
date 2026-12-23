.PHONY: fmt vet build test race audit verify run

fmt:
	gofmt -l .

vet:
	go vet ./...

build:
	go build ./...

test:
	go test ./...

race:
	go test -race ./...

audit:
	./scripts/audit.sh

verify: fmt vet build test race audit

run:
	go run -race ./cmd/api
