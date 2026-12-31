export PATH := $(HOME)/.bun/bin:$(HOME)/.cargo/bin:$(HOME)/.rustup/toolchains/stable-aarch64-apple-darwin/bin:$(PATH)
export RUSTUP_HOME := $(HOME)/.rustup
export CARGO_HOME := $(HOME)/.cargo

.PHONY: git-bundle wire-copy wire-check e2e e2e-phone test-e2e-phone meter dev dev-api dev-web dev-desktop web-install build artifacts test test-coverage lint pr-checks ci docker-up docker-down ios-device ios-sim ios-doctor

dev dev-api dev-web dev-desktop: export CROWBAR_HOME ?= $(CURDIR)/.crowbar

crowbar_root := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
dev-web: export CROWBAR_DEV_PORT ?= $(shell printf '%s' '$(crowbar_root)' | cksum | awk '{print 5300 + ($$1 % 600)}')

git_local := $(or $(ARTIFACT_DIR),$(CURDIR)/.artifacts)/.work/git/local
git_pinned := $(shell grep '^sha256=.' api/bundled-extensions.lock)
api_bundle = $(if $(git_pinned),,BUNDLE_LOCK=$(git_local)/bundled-extensions.lock BUNDLE_DIR=$(git_local))

git-bundle: web-install
ifeq ($(git_pinned),)
	$(MAKE) -C extensions/git bundle-lock
endif

dev: web-install
	@$(MAKE) dev-api & $(MAKE) dev-desktop & wait

dev-api: git-bundle
	$(MAKE) -C api dev $(api_bundle)

dev-web:
	$(MAKE) -C app/panes dev

dev-desktop: web-install
	cd app && cargo run -p crowbar

ARGS ?=
e2e:
	@bun tools/scripts/e2e/run.mjs --target=browser $(ARGS)

e2e-phone: git-bundle
	$(MAKE) -C api bundle-git $(api_bundle)
	@bun tools/scripts/e2e/phone/run.mjs $(ARGS)

test-e2e-phone: git-bundle
	$(MAKE) -C api bundle-git $(api_bundle)
	@cd tools/scripts/e2e/phone && bun test

meter: git-bundle
	$(MAKE) -C api bundle-git $(api_bundle)
	@bun tools/scripts/meter/run.mjs $(ARGS)

ios-device ios-sim ios-doctor: ios-%:
	@bash app/mobile/scripts/ios-install.sh $* $(if $(DRY_RUN),--dry-run)

web-install:
	$(MAKE) -C app/panes install

build: git-bundle
	@echo "Building web..."
	@$(MAKE) -C app/panes build
	@echo "Building Go daemon..."
	@$(MAKE) -C api build $(api_bundle)
	@echo "Building the desktop shell..."
	cd app && cargo build --release -p crowbar

artifacts: web-install
	$(MAKE) -C api wit-package extkit-package
	$(MAKE) -C app pane-sdk
	$(MAKE) $(if $(git_pinned),-C extensions/git pack,git-bundle)
	$(MAKE) -C api bundle-git $(api_bundle)

wire_source := api/internal/api/stream/testdata/wire.json
wire_copy := app/testdata/wire.json

wire-copy:
	cp $(wire_source) $(wire_copy)

wire-check:
	cmp $(wire_source) $(wire_copy)

test: wire-check artifacts
	@$(MAKE) -C api test
	@$(MAKE) -C app/panes test
	@$(MAKE) -C app/mobile test
	@$(MAKE) -C extensions/git extkit

lint: web-install
	@$(MAKE) -C api lint
	@$(MAKE) -C app/panes lint
	@$(MAKE) -C app/mobile lint

test-coverage: web-install
	@$(MAKE) -C api test-coverage
	@$(MAKE) -C app/panes test-coverage
	@$(MAKE) -C app/mobile test-coverage

pr-checks: lint test-coverage build
	@echo "All PR checks passed! ✓"

ci: lint test build

docker-up: web-install
	@$(MAKE) -C app/panes build
	docker compose -f tools/docker/docker-compose.yml up --build -d
	@echo "Crowbar running at https://localhost:$${CROWBAR_PORT:-3737} (self-signed TLS; pair with: docker compose -f tools/docker/docker-compose.yml exec crowbar crowbar pair)"

docker-down:
	docker compose -f tools/docker/docker-compose.yml down
