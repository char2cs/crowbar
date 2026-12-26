API := $(abspath ../../../..)
CARGO_TARGET_DIR ?= $(CURDIR)/target
GUEST_CORE := $(CARGO_TARGET_DIR)/wasm32-unknown-unknown/release/roundtrip_guest.wasm
GUEST_SOURCES := $(shell find guest/src -name '*.rs') guest/Cargo.toml guest/Cargo.lock $(shell find $(API)/wit -name '*.wit')

.PHONY: roundtrip bindings guest

roundtrip: bindings guest.wasm
	cd $(API) && go test -race -count=1 -tags 'noEmbed roundtrip' ./tools/witbind/testdata/roundtrip/...

bindings:
	cd $(API) && go run -tags noEmbed ./tools/witbind -wit wit/crowbar-extension@1 -out tools/witbind/testdata/roundtrip/bindings -pkg bindings -import github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings

guest: guest.wasm

guest.wasm: $(GUEST_SOURCES)
	cd guest && CARGO_TARGET_DIR=$(CARGO_TARGET_DIR) cargo build --release --locked --target wasm32-unknown-unknown
	wasm-tools component new $(GUEST_CORE) -o $@
