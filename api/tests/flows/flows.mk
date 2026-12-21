FLOWS_RUN := $(dir $(lastword $(MAKEFILE_LIST)))run
FLOWS_SHARDS ?= 4
FLOWS_SMOKE ?=
FLOWS_REPO := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))../../..)
FLOWS_CACHE ?= $(HOME)/.cache/crowbar-flows
FLOWS_DEVELOP_COMMIT := dffd60a57b449705d88b204c066869ed88ca7cac
FLOWS_DEVELOP_DIR := $(FLOWS_CACHE)/develop-$(FLOWS_DEVELOP_COMMIT)
FLOWS_DEVELOP_SRC := $(FLOWS_DEVELOP_DIR)/src
FLOWS_DEVELOP_DEV := $(FLOWS_DEVELOP_DIR)/dev/crowbar
FLOWS_DEVELOP_RELEASE := $(FLOWS_DEVELOP_DIR)/release/crowbar

export CROWBAR_FLOWS_DEVELOP_DEV := $(FLOWS_DEVELOP_DEV)
export CROWBAR_FLOWS_DEVELOP_RELEASE := $(FLOWS_DEVELOP_RELEASE)

.PHONY: flows-killwrite flows-baseline flows-develop flows-pr flows-full flows-real flows-repeat flows-budgets flows-chaos flows-soak flows-soak-nightly flows-soak-weekly

flows-develop: $(FLOWS_DEVELOP_DEV) $(FLOWS_DEVELOP_RELEASE)

$(FLOWS_DEVELOP_SRC)/.extracted:
	@rm -rf $(FLOWS_DEVELOP_SRC)
	@mkdir -p $(FLOWS_DEVELOP_SRC)
	@git -C $(FLOWS_REPO) archive $(FLOWS_DEVELOP_COMMIT) api app/panes | tar -x -C $(FLOWS_DEVELOP_SRC)
	@touch $@

$(FLOWS_DEVELOP_DEV): $(FLOWS_DEVELOP_SRC)/.extracted
	@mkdir -p $(dir $@)
	@cd $(FLOWS_DEVELOP_SRC)/api && go build -tags noEmbed -o $@ ./cmd/crowbar

$(FLOWS_DEVELOP_RELEASE): $(FLOWS_DEVELOP_SRC)/.extracted
	@mkdir -p $(dir $@)
	@cd $(FLOWS_DEVELOP_SRC)/app/panes && bun install --frozen-lockfile && bun --bun node_modules/vite/bin/vite.js build
	@$(MAKE) -C $(FLOWS_DEVELOP_SRC)/api embed-web
	@cd $(FLOWS_DEVELOP_SRC)/api && go build -o $@ ./cmd/crowbar

flows-baseline:
	@test -n "$(BIN)" || (echo 'usage: make flows-baseline BIN=<develop crowbar binary> [FLOWS_SHARDS=4]' && exit 1)
	@$(FLOWS_RUN)/baseline.sh "$(BIN)" $(FLOWS_SHARDS)

flows-pr: flows-develop
	@$(FLOWS_RUN)/pr.sh $(FLOWS_SHARDS) "$(FLOWS_SMOKE)"

flows-full: flows-develop
	@$(FLOWS_RUN)/full.sh $(FLOWS_SHARDS)

flows-real:
	@test -n "$(CREDENTIALS)" || (echo 'usage: make flows-real CREDENTIALS=<isolated credential home> [FLOWS_SHARDS=4]' && exit 1)
	@$(FLOWS_RUN)/real.sh "$(CREDENTIALS)" $(FLOWS_SHARDS)

flows-repeat:
	@test -n "$(N)" || (echo 'usage: make flows-repeat N=<count>' && exit 1)
	@$(FLOWS_RUN)/repeat.sh $(N)

flows-killwrite:
	@$(FLOWS_RUN)/killwrite.sh

flows-budgets:
	@test -n "$(BIN)" || (echo 'usage: make flows-budgets BIN=<crowbar binary> PACKAGE=<non-bundled extension package> (dedicated runner only)' && exit 1)
	@test -n "$(PACKAGE)" || (echo 'usage: make flows-budgets BIN=<crowbar binary> PACKAGE=<non-bundled extension package> (dedicated runner only)' && exit 1)
	@cd $(FLOWS_REPO) && CROWBAR_BUDGET_DEDICATED=1 CROWBAR_FLOWS_BIN="$(abspath $(BIN))" CROWBAR_BUDGET_PACKAGE="$(abspath $(PACKAGE))" go test -tags noEmbed -count=1 -run TestBudgets ./tests/flows/budget/

SOAK_DURATION ?= 5m
SOAK_BACKSTOP ?= 15m

flows-soak:
	@$(FLOWS_RUN)/soak.sh "$(SOAK_DURATION)" "$(SOAK_BACKSTOP)"

flows-soak-nightly:
	@$(MAKE) flows-soak SOAK_DURATION=8h SOAK_BACKSTOP=9h

flows-soak-weekly:
	@$(MAKE) flows-soak SOAK_DURATION=72h SOAK_BACKSTOP=73h

FLOWS_CHAOS_DIR := $(FLOWS_CACHE)/chaos

flows-chaos:
	@mkdir -p $(FLOWS_CHAOS_DIR)/fakes
	@bash -c 'source $(FLOWS_RUN)/lib.sh && flows_bundle_lock "$$1"' _ $(FLOWS_CHAOS_DIR)/bundled-extensions.lock
	@$(MAKE) -C $(FLOWS_REPO)/api bundle-git BUNDLE_LOCK=$(FLOWS_CHAOS_DIR)/bundled-extensions.lock
	@cd $(FLOWS_REPO)/api && \
		go build -tags testhooks,noEmbed,gitBundle -o $(FLOWS_CHAOS_DIR)/crowbar ./cmd/crowbar && \
		go build -tags noEmbed -o $(FLOWS_CHAOS_DIR)/fakes/claude ./tests/flows/fake/claude && \
		go build -tags noEmbed -o $(FLOWS_CHAOS_DIR)/fakes/codex ./tests/flows/fake/codex/cmd && \
		go build -tags noEmbed -o $(FLOWS_CHAOS_DIR)/fakes/hermes ./tests/flows/fake/hermes/cmd && \
		CROWBAR_FLOWS_BIN=$(FLOWS_CHAOS_DIR)/crowbar CROWBAR_FLOWS_FAKES=$(FLOWS_CHAOS_DIR)/fakes go test -tags noEmbed -count=1 -timeout 30m ./tests/flows/storm/...
