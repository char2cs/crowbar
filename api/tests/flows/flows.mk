FLOWS_RUN := $(dir $(lastword $(MAKEFILE_LIST)))run
FLOWS_SHARDS ?= 4
FLOWS_SMOKE ?=

.PHONY: flows-baseline flows-pr flows-full flows-real flows-repeat

flows-baseline:
	@test -n "$(BIN)" || (echo 'usage: make flows-baseline BIN=<develop crowbar binary> [FLOWS_SHARDS=4]' && exit 1)
	@$(FLOWS_RUN)/baseline.sh "$(BIN)" $(FLOWS_SHARDS)

flows-pr:
	@$(FLOWS_RUN)/pr.sh $(FLOWS_SHARDS) "$(FLOWS_SMOKE)"

flows-full:
	@$(FLOWS_RUN)/full.sh $(FLOWS_SHARDS)

flows-real:
	@test -n "$(CREDENTIALS)" || (echo 'usage: make flows-real CREDENTIALS=<isolated credential home> [FLOWS_SHARDS=4]' && exit 1)
	@$(FLOWS_RUN)/real.sh "$(CREDENTIALS)" $(FLOWS_SHARDS)

flows-repeat:
	@test -n "$(N)" || (echo 'usage: make flows-repeat N=<count>' && exit 1)
	@$(FLOWS_RUN)/repeat.sh $(N)
