.PHONY: generate dev build test test-integration bench bench-update test-coverage lint lint-backlog deadcode govet pr-checks missing-tests embed-web descriptor-check descriptor-live

generate:
	go generate ./...

embed-web:
	@test -d ../app/panes/dist || (echo "ERROR: app/panes/dist not found. Run 'cd ../app/panes && bun run build' first." && exit 1)
	rm -rf cmd/crowbar/web/dist
	mkdir -p cmd/crowbar/web
	cp -r ../app/panes/dist cmd/crowbar/web/dist
	# Precompressed siblings for the static handler (internal/api/static.go):
	# browser mode gets gzip with no per-request compression work.
	find cmd/crowbar/web/dist -type f \( -name '*.js' -o -name '*.mjs' -o -name '*.css' -o -name '*.html' -o -name '*.json' -o -name '*.svg' -o -name '*.wasm' -o -name '*.ttf' \) -size +1k -exec gzip -k -n -9 {} +

# Dev isolation: root all daemon state at <workspace>/.crowbar, not ~/.crowbar
# (see root Makefile). Applies when this target is invoked directly too.
dev: export CROWBAR_HOME ?= $(abspath ..)/.crowbar
dev:
	go run -tags noEmbed ./cmd/crowbar serve --host tcp://127.0.0.1:3737

build: generate embed-web
	go build -o bin/crowbar ./cmd/crowbar

test: generate
	go test -tags noEmbed -race ./...

test-integration:
	go test -tags 'integration noEmbed' -race -v -timeout 600s -p 1 ./...

bench:
	@test -d tests/integration/bench || (echo 'ERROR: tests/integration/bench not found' && exit 1)
	go test -tags 'integration noEmbed' -run='^$$' -bench=. -benchmem -timeout 300s ./tests/integration/bench/...

bench-update:
	@test -d tests/integration/bench || (echo 'ERROR: tests/integration/bench not found' && exit 1)
	UPDATE_BASELINE=1 go test -tags 'integration noEmbed' -run='^$$' -bench=. -benchmem -timeout 300s ./tests/integration/bench/...

COVERPKG := $(shell go list -tags noEmbed ./... | grep -v '/cmd/' | paste -sd, -)

# NOTE: coverage gate covers unit tests only (-tags integration is intentionally excluded).
# Integration tests are exercised separately via `make test-integration`.
# /cmd/ packages are excluded by the grep filter.
# tests/integration and tests/kit packages are excluded implicitly because every file
# in those directories carries //go:build integration and go list omits them without -tags integration.
#
# The floor is 92, matching .github/workflows/ci.yml. It used to say 95 here while CI
# gated 92, so `make test-coverage` failed locally on a tree CI would pass — a local
# gate that cries wolf is a gate people learn to ignore. 95 remains the GOAL; raise
# both together as the real gaps (workspace reparenting handlers, LSP process
# lifecycle, a WS handler) get covered.
#
# -count=1 is load-bearing: under -coverpkg=<everything>, a CACHED test binary still
# emits coverage blocks for every package, so a cached result compiled against older
# source carries stale line ranges that `go tool cover` merges against current source,
# misattributing whole functions and reporting a false ~91.4%. A cold run measures 92.4%.
test-coverage: generate
	@go test -tags noEmbed -race -count=1 -coverpkg=$(COVERPKG) -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | awk '/^total:/{gsub("%",""); if ($$3+0 < 92) {print "Coverage " $$3 "% is below 92% threshold"; exit 1} else {print "Coverage " $$3 "% OK"}}'
	@rm -f coverage.out

lint: generate
	golangci-lint run --build-tags noEmbed ./...

# The whole backlog, ignoring .golangci.yml's new-from-rev ratchet.
lint-backlog: generate
	golangci-lint run --build-tags noEmbed --new-from-rev= ./...

# Functions reachable only from tests; deadcode-baseline.txt may only shrink.
deadcode: generate
	scripts/deadcode-check.sh

govet: generate
	go vet -tags noEmbed ./...

# Static rules over every provider descriptor (shipped + overrides under CROWBAR_HOME).
descriptor-check:
	go run -tags noEmbed ./cmd/crowbar descriptor validate

# Live conformance against an installed CLI: make descriptor-live P=codex [TURN=1] [CWD=dir].
# TURN=1 runs one real (billed) model turn; CWD should be a directory the CLI trusts.
descriptor-live:
	@test -n "$(P)" || (echo 'usage: make descriptor-live P=claude|codex [TURN=1] [CWD=dir]' && exit 1)
	go run -tags noEmbed ./cmd/crowbar descriptor test $(P) --live $(if $(TURN),--turn,) $(if $(CWD),--cwd $(CWD),)

# test-integration is excluded here; run it separately or in CI with a live repo.
pr-checks: lint deadcode test test-coverage govet

missing-tests:
	@for d in $$(go list -tags noEmbed -f '{{.Dir}}' ./... | grep -v '/cmd/'); do \
		if ls $$d/*_test.go >/dev/null 2>&1; then continue; fi; \
		if grep -lq '^func [A-Z]' $$d/*.go 2>/dev/null; then \
			echo "package without tests: $$d"; \
		fi; \
	done
