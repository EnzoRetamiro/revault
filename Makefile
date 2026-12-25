IMAGE := $(shell awk -F'"' '/^const Image = "/ {print $$2}' internal/sandbox/sandbox.go)
BINARY := bin/revault$(shell go env GOEXE)

.PHONY: setup build test lint fmt race integration-test demo benchmark clean

setup:
	go mod download
	docker pull "$(IMAGE)"

build:
	go build -trimpath -o $(BINARY) ./cmd/revault

fmt:
	gofmt -w cmd internal

lint:
	@test -z "$$(gofmt -l cmd internal)" || (gofmt -l cmd internal && exit 1)
	go vet -tags integration ./...

test:
	go test ./...

race:
	go test -count=1 -race ./...

integration-test:
	go test -tags integration -timeout 15m -count=1 ./...

demo: build
	$(BINARY) demo

benchmark: build
	bash scripts/benchmark.sh

clean:
	rm -f bin/revault bin/revault.exe
