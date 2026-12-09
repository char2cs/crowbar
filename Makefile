export PATH := $(HOME)/.bun/bin:$(HOME)/.cargo/bin:$(HOME)/.rustup/toolchains/stable-aarch64-apple-darwin/bin:$(PATH)
export RUSTUP_HOME := $(HOME)/.rustup
export CARGO_HOME := $(HOME)/.cargo

.PHONY: e2e meter dev dev-api dev-web dev-desktop seed seed-chat web-install build artifacts test test-coverage lint pr-checks ci docker-up docker-down ios-device ios-sim ios-doctor

dev dev-api dev-web dev-desktop seed seed-chat: export CROWBAR_HOME ?= $(CURDIR)/.crowbar

crowbar_root := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
dev-web: export CROWBAR_DEV_PORT ?= $(shell printf '%s' '$(crowbar_root)' | cksum | awk '{print 5300 + ($$1 % 600)}')

dev:
	@$(MAKE) dev-api & $(MAKE) dev-desktop & wait

dev-api:
	$(MAKE) -C api dev

dev-web:
	$(MAKE) -C app/panes dev

dev-desktop: web-install
	cd app && cargo run -p crowbar

HOST ?= unix://
seed:
	@cd api && go run -tags noEmbed ./cmd/crowbar-seed --host $(HOST)

WORKSPACE_ID ?=
TURNS ?= 20
TOOL_CALLS ?= 5

seed-chat:
	@test -n "$(WORKSPACE_ID)" || (echo "usage: make seed-chat WORKSPACE_ID=<id> [TURNS=20] [TOOL_CALLS=5]" && exit 1)
	@cd api && go run -tags noEmbed ./cmd/crowbar-seed-chat --workspace-id $(WORKSPACE_ID) --turns $(TURNS) --tool-calls $(TOOL_CALLS)

ARGS ?=
e2e:
	@bun tools/scripts/e2e/run.mjs --target=browser $(ARGS)

meter:
	@bun tools/scripts/meter/run.mjs $(ARGS)

ios-device ios-sim ios-doctor: ios-%:
	@bash app/mobile/scripts/ios-install.sh $* $(if $(DRY_RUN),--dry-run)

web-install:
	$(MAKE) -C app/panes install

build:
	@echo "Building web..."
	@$(MAKE) -C app/panes build
	@echo "Building Go daemon..."
	@$(MAKE) -C api build
	@echo "Building the desktop shell..."
	cd app && cargo build --release -p crowbar

artifacts:
	$(MAKE) -C api wit-package extkit-package
	$(MAKE) -C app pane-sdk
	$(MAKE) -C extensions/git pack
	$(MAKE) -C api bundle-git

test: artifacts
	@$(MAKE) -C api test
	@$(MAKE) -C app/panes test
	@$(MAKE) -C app/mobile test
	@$(MAKE) -C extensions/git extkit

lint:
	@$(MAKE) -C api lint
	@$(MAKE) -C app/panes lint
	@$(MAKE) -C app/mobile lint

test-coverage:
	@$(MAKE) -C api test-coverage
	@$(MAKE) -C app/panes test-coverage
	@$(MAKE) -C app/mobile test-coverage

pr-checks: lint test-coverage build
	@echo "All PR checks passed! ✓"

ci: lint test build

docker-up:
	@$(MAKE) -C app/panes build
	docker compose -f tools/docker/docker-compose.yml up --build -d
	@echo "Crowbar running at https://localhost:$${CROWBAR_PORT:-3737} (self-signed TLS; pair with: docker compose -f tools/docker/docker-compose.yml exec crowbar crowbar pair)"

docker-down:
	docker compose -f tools/docker/docker-compose.yml down
