.PHONY: generate dev build test bench bench-update test-coverage lint lint-backlog deadcode govet pr-checks missing-tests embed-web descriptor-check descriptor-live wit-check witbind runtime-checks wit-package extkit-package bundle-git wkg-publish

ARTIFACT := ../tools/scripts/artifact.sh
STAGING := bin/artifacts
WIT_DIR := wit/crowbar-extension@1
WIT_VERSION := $(shell sed -n 's/^package crowbar:extension@\(.*\);$$/\1/p' $(WIT_DIR)/world.wit)
WITBIND_OUT ?= internal/engine/extension/runtime/wit
WITBIND_PKG ?= wit
WITBIND_IMPORT ?= github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit
RUNTIME_CHECKS := TestCheck|TestPermissionRoundTrip|TestAllowedWASIImports
BUNDLE_LOCK := bundled-extensions.lock
BUNDLE_DIR := $(ARTIFACT_DIR)
BUNDLE_STAGE ?= internal/engine/extension/internal/seed/git.crowbar-ext

generate:
	go generate ./...

embed-web:
	@test -d ../app/panes/dist || (echo "ERROR: app/panes/dist not found. Run 'cd ../app/panes && bun run build' first." && exit 1)
	rm -rf cmd/crowbar/web/dist
	mkdir -p cmd/crowbar/web
	cp -r ../app/panes/dist cmd/crowbar/web/dist
	find cmd/crowbar/web/dist -type f \( -name '*.js' -o -name '*.mjs' -o -name '*.css' -o -name '*.html' -o -name '*.json' -o -name '*.svg' -o -name '*.wasm' -o -name '*.ttf' \) -size +1k -exec gzip -k -n -9 {} +

dev: export CROWBAR_HOME ?= $(abspath ..)/.crowbar
dev: bundle-git generate
	go run -tags 'noEmbed gitBundle' ./cmd/crowbar serve --host tcp://127.0.0.1:3737

build: bundle-git generate embed-web
	go build -tags gitBundle -o bin/crowbar ./cmd/crowbar

test: generate
	go test -tags noEmbed -race ./...

BENCH_PKGS := ./internal/api/stream/... ./internal/engine/git/... ./internal/app/...
BENCH_RUN = go test -tags noEmbed -run='^$$' -bench=. -benchmem -timeout 300s $(BENCH_PKGS)

bench:
	$(BENCH_RUN)

bench-update:
	$(BENCH_RUN)

COVERPKG = $(shell go list -tags noEmbed ./... | grep -v '/cmd/' | paste -sd, -)

test-coverage: generate
	@go test -tags noEmbed -race -count=1 -coverpkg=$(COVERPKG) -coverprofile=coverage.out ./...
	@sed -i.all '/_witbind\.go:/d' coverage.out
	@go tool cover -func=coverage.out | awk '/^total:/{gsub("%",""); if ($$3+0 < 92) {print "Coverage " $$3 "% is below 92% threshold"; exit 1} else {print "Coverage " $$3 "% OK"}}'
	@rm -f coverage.out coverage.out.all

lint: generate
	golangci-lint run --build-tags noEmbed ./...

lint-backlog: generate
	golangci-lint run --build-tags noEmbed --new-from-rev= ./...

deadcode: generate
	scripts/deadcode-check.sh

govet: generate
	go vet -tags noEmbed ./...

descriptor-check:
	go run -tags noEmbed ./cmd/crowbar descriptor validate

descriptor-live:
	@test -n "$(P)" || (echo 'usage: make descriptor-live P=claude|codex [TURN=1] [CWD=dir]' && exit 1)
	go run -tags noEmbed ./cmd/crowbar descriptor test $(P) --live $(if $(TURN),--turn,) $(if $(CWD),--cwd $(CWD),)

pr-checks: lint deadcode test test-coverage govet

missing-tests:
	@for d in $$(go list -tags noEmbed -f '{{.Dir}}' ./... | grep -v '/cmd/'); do \
		if ls $$d/*_test.go >/dev/null 2>&1; then continue; fi; \
		if grep -lq '^func [A-Z]' $$d/*.go 2>/dev/null; then \
			echo "package without tests: $$d"; \
		fi; \
	done

wit-check:
	wasm-tools component wit $(WIT_DIR) >/dev/null

witbind:
	go run -tags noEmbed ./tools/witbind -wit $(WIT_DIR) -out $(WITBIND_OUT) -pkg $(WITBIND_PKG) -import $(WITBIND_IMPORT)

runtime-checks: generate
	go test -race -count=1 -tags noEmbed -run '$(RUNTIME_CHECKS)' ./internal/engine/extension/runtime/...

wit-package: wit-check
	@test -n "$(WIT_VERSION)" || (echo 'wit-package: no package version in $(WIT_DIR)/world.wit' && exit 1)
	mkdir -p $(STAGING)
	cd $(STAGING) && wkg build --wit-dir $(abspath $(WIT_DIR)) --output crowbar-extension.wasm
	$(ARTIFACT) publish wit crowbar-extension $(WIT_VERSION) $(STAGING)/crowbar-extension.wasm

extkit-package: generate
	@test -n "$(WIT_VERSION)" || (echo 'extkit-package: no package version in $(WIT_DIR)/world.wit' && exit 1)
	mkdir -p $(STAGING)
	go test -c -tags noEmbed -o $(STAGING)/extkit.test ./tests/extkit
	$(ARTIFACT) publish extkit extkit $(WIT_VERSION) $(STAGING)/extkit.test
	printf '{"version":"%s","wit-version":"%s"}\n' "$(WIT_VERSION)" "$(WIT_VERSION)" >"$$(dirname "$$($(ARTIFACT) resolve extkit extkit $(WIT_VERSION))")/extkit.json"

bundle-git:
	@set -e; name=$$(sed -n 's/^name=//p' $(BUNDLE_LOCK)); version=$$(sed -n 's/^version=//p' $(BUNDLE_LOCK)); sha=$$(sed -n 's/^sha256=//p' $(BUNDLE_LOCK)); \
		test -n "$$name" -a -n "$$version" -a -n "$$sha" || (echo 'bundle-git: $(BUNDLE_LOCK) does not pin name, version and sha256; run make dev-api or make build at the repository root' && exit 1); \
		mkdir -p $(dir $(BUNDLE_STAGE)) && \
		cp "$$(ARTIFACT_DIR='$(BUNDLE_DIR)' $(ARTIFACT) resolve extension "$$name" "$$version" "$$sha")" $(BUNDLE_STAGE)

wkg-publish:
	@test -n "$(WKG_REGISTRY)" || (echo 'usage: make wkg-publish WKG_REGISTRY=<oci registry>; run by the release job, never on a PR' && exit 1)
	wkg publish --registry "$(WKG_REGISTRY)" "$$($(ARTIFACT) resolve wit crowbar-extension $(WIT_VERSION))"

include tests/flows/flows.mk
