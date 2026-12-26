GO ?= go
GOFUMPT ?= gofumpt

.PHONY: build test lint check

build:
	$(GO) build -o bin/rabbyte .

test:
	$(GO) test -race ./...

lint:
	test -z "$(shell $(GOFUMPT) -l .)"
	$(GO) vet ./...

check:
	$(GO) run . go .
