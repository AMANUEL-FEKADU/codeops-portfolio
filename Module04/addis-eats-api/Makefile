.PHONY: verify fmt vet test race api audit shutdown

verify: fmt vet test race

fmt:
	gofmt -l .

vet:
	go vet ./...

test:
	go test ./...

race:
	go test -race ./...

api:
	newman run postman/addis-eats.json -e postman/local.json

audit:
	./scripts/audit.sh

shutdown:
	./scripts/shutdown_probe.sh
