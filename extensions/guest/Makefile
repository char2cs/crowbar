.PHONY: check-tools wit-artifact fetch bindings build vet no-reflect-json test wasm-target wasm-test verify lint deadcode coverage clean

include toolchain.mk

BINDINGS := bindings
GUEST_EXPORTS := $(BINDINGS)/crowbar/extension/guest/guest.wasm.go
WORK := $(GUEST_WORK)
PACKAGES = $$(go list ./... | grep -v '/$(BINDINGS)/')
CONSUMER := $(ROOT)/extensions/git
MODULE_FILTER := github.com/char2cs/crowbar/extensions/guest($$|/)
COVERAGE := $(WORK)/coverage.out

check-tools:
	tinygo version | grep -q '^tinygo version $(TINYGO_VERSION) '
	wasm-tools --version | grep -q '^wasm-tools $(WASM_TOOLS_VERSION)'
	wit-bindgen --version | grep -qE '^wit-bindgen-cli $(WIT_BINDGEN_VERSION)( |$$)'

wit-artifact:
	@$(ARTIFACT) resolve wit crowbar-extension $(WIT_VERSION) >/dev/null 2>&1 || $(MAKE) -C $(ROOT)/api wit-package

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

build: bindings
	go build ./...

vet: bindings
	go vet $(PACKAGES)

no-reflect-json:
	! grep -rln '"encoding/json"' --include='*.go' --exclude='*_test.go' --exclude='json_decode.go' --exclude-dir=$(BINDINGS) .

test: bindings
	go test -race -count=1 ./...

wasm-target: bindings
	mkdir -p $(WORK)
	printf '{"inherits":["wasip1"],"ldflags":["$(WASM_MOST_MEMORY)"],"emulator":"node --no-warnings $(WASM_RUNNER) {tmpDir} {}"}\n' >$(WASM_TARGET)

wasm-test: wasm-target
	GOTOOLCHAIN=$(TINYGO_GOTOOLCHAIN) tinygo test -target=$(WASM_TARGET) $(PACKAGES)

verify: build vet no-reflect-json test wasm-test

lint: bindings
	golangci-lint run --config $(ROOT)/api/.golangci.yml --new-from-rev= ./...

deadcode: bindings
	dead=$$(cd $(CONSUMER) && GOOS=wasip1 GOARCH=wasm deadcode -filter='$(MODULE_FILTER)' .); \
		test -z "$$dead" || { echo "$$dead"; exit 1; }

coverage: bindings
	mkdir -p $(WORK)
	go test -count=1 -coverpkg="$$(echo $(PACKAGES) | tr ' ' ',')" -coverprofile=$(COVERAGE) ./...
	go tool cover -func=$(COVERAGE) | awk '/^total:/{gsub("%",""); if ($$3+0 < $(COVERAGE_FLOOR)) {print "Coverage " $$3 "% is below $(COVERAGE_FLOOR)% threshold"; exit 1} else {print "Coverage " $$3 "% OK"}}'

clean:
	rm -rf $(WORK) $(BINDINGS)
