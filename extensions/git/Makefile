.PHONY: check-tools wit-artifact extkit-artifact pane-sdk-artifact engine fetch bindings vet-handwritten no-reflect-json test-lists wasm-target wasm-test wasm-test-full test verify build ui ui-lock ui-lock-verify pack bundle-lock extkit clean

SHELL := bash
.SHELLFLAGS := -euo pipefail -c

TINYGO_VERSION := 0.44.0
TINYGO_GOTOOLCHAIN := go1.25.5
WASM_TOOLS_VERSION := 1.263.0
WIT_BINDGEN_VERSION := 0.53.1
WIT_BINDGEN_GO_VERSION := v0.7.0

WIT_VERSION := 1.0.0
EXTKIT_VERSION := 1.0.0
PANE_SDK_VERSION := 1.1.0
WIT_WORLD := crowbar:extension/extension@$(WIT_VERSION)
BUILD_WORLD := crowbar:fetch/fetch@0.0.0
WASI_CLI := wasi:cli/imports@0.2.0
IMPORT_ALLOWED := ^import (crowbar:extension/[a-z-]+@$(WIT_VERSION)|wasi:(io/(error|poll|streams)|cli/(environment|exit|stdin|stdout|stderr|terminal-[a-z]+)|filesystem/(types|preopens)|clocks/(wall-clock|monotonic-clock)|random/random)@0\.2\.0);$$

MANIFEST := crowbar.extension.yaml
UI_DIR := ui
ID = $(shell sed -n 's/^id:[[:space:]]*\([^[:space:]#]*\).*/\1/p' $(MANIFEST))
VERSION = $(shell sed -n 's/^version:[[:space:]]*\([^[:space:]#]*\).*/\1/p' $(MANIFEST))
BINDINGS := internal/bindings
GUEST_EXPORTS := $(BINDINGS)/crowbar/extension/guest/guest.wasm.go

ROOT := $(abspath ../..)
ARTIFACT := $(ROOT)/tools/scripts/artifact.sh
SUBJECT := report/extkit-subject.json
EXTKIT_BINARY = $(or $(EXTKIT),$$($(ARTIFACT) resolve extkit extkit $(EXTKIT_VERSION)))
UI_LOCK := $(UI_DIR)/bun.lock
PANE_SDK_TARBALL = $$($(ARTIFACT) resolve pane-sdk pane-sdk $(PANE_SDK_VERSION))
export ARTIFACT_DIR := $(or $(ARTIFACT_DIR),$(ROOT)/.artifacts)
WORK := $(ARTIFACT_DIR)/.work/git
CROWBAR ?= $(WORK)/crowbar
ENGINE_TAGS := testhooks,noEmbed,gitBundle
STAGE := $(WORK)/stage
WASM_MOST_MEMORY := --max-memory=67108864
WASM_TARGET := $(WORK)/wasip1-node.json
WASM_RUNNER := $(CURDIR)/report/wasm-runner.mjs
WASM_BOUNDARY_PACKAGES := guest/...
WASM_PACKAGES := branchimport branchimport/plan branchout/cutting branchout/dialog branchout/notice branchout/rename branchout/repository change change/blocker change/folder cli cli/output decorate decorate/mark diff/arg diff/command diff/commit diff/excerpt diff/hunk diff/part diff/scan diff/untracked discard discard/fault discard/plan discard/request discard/risk discard/submission folder folder/drift folder/failure folder/owner folder/record folder/repo forge forge/avatar forge/cache forge/fault forge/identity forge/kind forge/provider forge/pull forge/run forge/toolcheck guest/... ignore/... integrate integrate/combine integrate/internal/commit integrate/internal/input integrate/internal/retry integrate/internal/strategy integrate/lifecycle integrate/refuse integrate/reparent integrate/retrystate integrate/run lock/... merge merge/internal/settle migrate/... repoimport/... review/... rowaction/... schedule/... side/fault side/source status/porcelain tool/... worktree/checkout worktree/fault
WASM_GITLESS_PACKAGES := branchout diff provision/... search/...
NATIVE_PACKAGES := app/... diff/listing integrate/internal/selection merge/audit merge/move merge/save merge/internal/fault merge/internal/join merge/internal/runner side status workingside worktree
WASM_GITLESS_TESTS := Codec
WASM_APP_TESTS := ^TestRetryDispatchesOnTheKindOfTheRetryState$$
PACKAGES := $(WORK)/package
PACKAGE = $(PACKAGES)/$(ID)-$(VERSION).crowbar-ext
LOCAL := $(WORK)/local
PUBLISH_DIR = $(ARTIFACT_DIR)
EXTKIT_LOG := $(WORK)/extkit/report.txt

check-tools:
	tinygo version | grep -q '^tinygo version $(TINYGO_VERSION) '
	wasm-tools --version | grep -q '^wasm-tools $(WASM_TOOLS_VERSION)'
	wit-bindgen --version | grep -qE '^wit-bindgen-cli $(WIT_BINDGEN_VERSION)( |$$)'

wit-artifact:
	@$(ARTIFACT) resolve wit crowbar-extension $(WIT_VERSION) >/dev/null 2>&1 || $(MAKE) -C $(ROOT)/api wit-package

extkit-artifact:
	@$(ARTIFACT) resolve extkit extkit $(EXTKIT_VERSION) >/dev/null 2>&1 || $(MAKE) -C $(ROOT)/api extkit-package

pane-sdk-artifact:
	@$(ARTIFACT) resolve pane-sdk pane-sdk $(PANE_SDK_VERSION) >/dev/null 2>&1 || $(MAKE) -C $(ROOT)/app pane-sdk

fetch: check-tools wit-artifact
	rm -rf $(WORK)/wit $(WORK)/crowbar-extension
	mkdir -p $(WORK)/wit $(WORK)/crowbar-extension
	wasm-tools component wit "$$($(ARTIFACT) resolve wit crowbar-extension $(WIT_VERSION))" --out-dir $(WORK)/crowbar-extension
	printf 'package crowbar:fetch@0.0.0;\n\nworld fetch {\n  include $(WIT_WORLD);\n  include $(WASI_CLI);\n}\n' >$(WORK)/wit/world.wit
	cp wkg.toml $(WORK)/wkg.toml
	if [ -f wkg.lock ]; then cp wkg.lock $(WORK)/wkg.lock; fi
	cd $(WORK) && wkg fetch wit
	sed "/^#/d" $(WORK)/wkg.lock >wkg.lock

bindings: fetch
	rm -rf $(BINDINGS)
	go run go.bytecodealliance.org/cmd/wit-bindgen-go@$(WIT_BINDGEN_GO_VERSION) generate -w $(WIT_WORLD) -o $(BINDINGS) -p "$$(go list -m)/$(BINDINGS)" $(WORK)/wit
	awk -v module="$$(go list -m)" -f scripts/free-params.awk $(GUEST_EXPORTS) >$(WORK)/guest.wasm.go
	mv $(WORK)/guest.wasm.go $(GUEST_EXPORTS)
	test "$$(grep -c 'handover.Free(' $(GUEST_EXPORTS))" -eq 5

vet-handwritten: bindings
	go vet $$(go list ./... | grep -v '/$(BINDINGS)/')

no-reflect-json:
	! grep -rln '"encoding/json"' --include='*.go' --exclude='*_test.go' --exclude='json_decode.go' --exclude-dir=$(notdir $(BINDINGS)) internal

test-lists:
	@for dir in $$(find internal -name '*_test.go' -printf '%h\n' | sort -u | sed 's|^internal/||' | grep -Ev '^(wire|host|bindings)(/|$$)'); do \
		hits=0; \
		for entry in $(WASM_PACKAGES) $(WASM_GITLESS_PACKAGES) $(NATIVE_PACKAGES); do \
			case "$$entry" in \
				*/...) base=$${entry%/...}; if [ "$$dir" = "$$base" ] || [ "$${dir#$$base/}" != "$$dir" ]; then hits=$$((hits+1)); fi ;; \
				*) if [ "$$dir" = "$$entry" ]; then hits=$$((hits+1)); fi ;; \
			esac; \
		done; \
		[ "$$hits" -eq 1 ] || { echo "test-lists: internal/$$dir is in $$hits test lists, want 1"; exit 1; }; \
	done
	@for entry in $(WASM_PACKAGES) $(WASM_GITLESS_PACKAGES) $(NATIVE_PACKAGES); do \
		[ -d "internal/$${entry%/...}" ] || { echo "test-lists: internal/$$entry is listed but does not exist"; exit 1; }; \
	done

wasm-target: bindings
	mkdir -p $(WORK)
	printf '{"inherits":["wasip1"],"ldflags":["$(WASM_MOST_MEMORY)"],"emulator":"node --no-warnings $(WASM_RUNNER) {tmpDir} {}"}\n' >$(WASM_TARGET)

wasm-test: wasm-target
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo test -target=$(WASM_TARGET) . $(addprefix ./internal/,$(WASM_BOUNDARY_PACKAGES))

wasm-test-full: wasm-target
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo test -target=$(WASM_TARGET) $(addprefix ./internal/,$(WASM_PACKAGES))
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo test -target=$(WASM_TARGET) -run '$(WASM_GITLESS_TESTS)' $(addprefix ./internal/,$(WASM_GITLESS_PACKAGES))
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo test -target=$(WASM_TARGET) -run '$(WASM_APP_TESTS)' ./internal/app/session
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo test -target=$(WASM_TARGET) .

test: bindings
	go test -race -count=1 ./...

verify: vet-handwritten no-reflect-json test-lists test wasm-test

build: bindings
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo build -target=wasip2 -no-debug -wit-package $(WORK)/wit -wit-world $(BUILD_WORLD) -o $(WORK)/extension.wasm .
	wasm-tools validate $(WORK)/extension.wasm
	wasm-tools component wit $(WORK)/extension.wasm >$(WORK)/extension.wit
	! grep -E '^[[:space:]]*import ' $(WORK)/extension.wit | sed 's/^[[:space:]]*//' | grep -Ev '$(IMPORT_ALLOWED)'

ui-lock-verify: pane-sdk-artifact
	@actual=$$(openssl dgst -sha512 -binary "$(PANE_SDK_TARBALL)" | openssl base64 -A); \
		locked=$$(sed -n 's/.*"@crowbar\/pane-sdk@[^"]*", {}, "sha512-\([^"]*\)".*/\1/p' $(UI_LOCK)); \
		test "$$actual" = "$$locked" || { \
			echo 'ui-lock-verify: the pane-sdk tarball no longer matches $(UI_LOCK)'; \
			echo 'any change to app/panes sdk republishes the tarball; refresh the lock in the same PR with: make -C extensions/git ui-lock'; \
			exit 1; }

ui-lock: pane-sdk-artifact
	rm -rf $(UI_DIR)/.deps && mkdir -p $(UI_DIR)/.deps
	cp "$(PANE_SDK_TARBALL)" $(UI_DIR)/.deps/
	cd $(UI_DIR) && bun install --lockfile-only
	sed -i.bak 's|\("@crowbar/pane-sdk@[^"]*", {}, "sha512-\)[^"]*|\1'"$$(openssl dgst -sha512 -binary "$(PANE_SDK_TARBALL)" | openssl base64 -A | sed 's/[|&]/\\&/g')"'|' $(UI_LOCK) && rm $(UI_LOCK).bak

ui: fetch ui-lock-verify
	if [ -f $(UI_DIR)/package.json ]; then \
		rm -rf $(UI_DIR)/.deps && mkdir -p $(UI_DIR)/.deps && \
		cp "$$($(ARTIFACT) resolve pane-sdk pane-sdk $(PANE_SDK_VERSION))" $(UI_DIR)/.deps/ && \
		cd $(UI_DIR) && bun install --frozen-lockfile && bun --bun run build; \
	fi

pack: build ui ui-lock-verify
	rm -rf $(STAGE)
	mkdir -p $(STAGE)/tools $(STAGE)/events
	cp $(WORK)/extension.wasm $(STAGE)/extension.wasm
	cp tools/*.schema.json $(STAGE)/tools/
	cp events/*.schema.json $(STAGE)/events/
	if [ -d $(UI_DIR)/dist ]; then cp -R $(UI_DIR)/dist $(STAGE)/ui; fi
	ARTIFACT_DIR='$(PUBLISH_DIR)' scripts/pack.sh $(MANIFEST) $(STAGE) $(PACKAGES)

bundle-lock:
	rm -rf $(LOCAL)
	$(MAKE) pack PUBLISH_DIR=$(LOCAL)
	sha=$$(ARTIFACT_DIR='$(LOCAL)' $(ARTIFACT) publish extension $(ID) $(VERSION) $(PACKAGE)); \
		printf 'name=%s\nversion=%s\nsha256=%s\n' '$(ID)' '$(VERSION)' "$$sha" >$(LOCAL)/bundled-extensions.lock

engine: bundle-lock
	$(MAKE) -C $(ROOT)/api generate bundle-git BUNDLE_LOCK=$(LOCAL)/bundled-extensions.lock BUNDLE_DIR=$(LOCAL)
	cd $(ROOT)/api && go build -tags '$(ENGINE_TAGS)' -o $(CROWBAR) ./cmd/crowbar

extkit: engine extkit-artifact
	mkdir -p $(WORK)/extkit
	cp "$(EXTKIT_BINARY)" $(WORK)/extkit/extkit.test
	chmod +x $(WORK)/extkit/extkit.test
	$(WORK)/extkit/extkit.test -test.v -extension=$(PACKAGE) -crowbar=$(CROWBAR) -subject=$(SUBJECT) | tee $(EXTKIT_LOG)
	GIT_PACKAGE=$(PACKAGE) GIT_EXTKIT_LOG=$(EXTKIT_LOG) go test -tags package -count=1 ./report

clean:
	rm -rf $(WORK) $(BINDINGS)
