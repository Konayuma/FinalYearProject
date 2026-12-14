GO ?= $(if $(wildcard .tools/go/bin/go),.tools/go/bin/go,go)

.PHONY: setup api web test build run smoke
setup:
	$(GO) mod download
	npm --prefix web ci

api:
	$(GO) run ./cmd/controlplane

web:
	npm --prefix web run dev

test:
	$(GO) test ./...
	$(GO) vet ./...
	npm --prefix web run build

build:
	$(GO) build -o bin/simulator ./cmd/simulator
	$(GO) build -o bin/controlplane ./cmd/controlplane
	npm --prefix web run build

run: build
	./bin/controlplane

smoke: build
	npm --prefix web test

.PHONY: benchmark package
benchmark: build
	./scripts/benchmark.sh

package: build
	GO="$(GO)" ./scripts/package.sh
