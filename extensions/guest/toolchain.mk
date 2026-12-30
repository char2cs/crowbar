SHELL := bash
.SHELLFLAGS := -euo pipefail -c

TINYGO_VERSION := 0.44.0
TINYGO_GOTOOLCHAIN := go1.25.5
WASM_TOOLS_VERSION := 1.263.0
WIT_BINDGEN_VERSION := 0.53.1
WIT_BINDGEN_GO_VERSION := v0.7.0
WIT_VERSION := 1.0.0
WIT_WORLD := crowbar:extension/extension@$(WIT_VERSION)
BUILD_WORLD := crowbar:fetch/fetch@0.0.0
WASI_CLI := wasi:cli/imports@0.2.0
COVERAGE_FLOOR := 92

GUEST := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
ROOT := $(abspath $(GUEST)/../..)
ARTIFACT := $(ROOT)/tools/scripts/artifact.sh
export ARTIFACT_DIR := $(or $(ARTIFACT_DIR),$(ROOT)/.artifacts)
GUEST_WORK := $(ARTIFACT_DIR)/.work/guest
WASM_MOST_MEMORY := --max-memory=67108864
WASM_RUNNER := $(GUEST)/scripts/wasm-runner.mjs
WASM_TARGET = $(WORK)/wasip1-node.json
