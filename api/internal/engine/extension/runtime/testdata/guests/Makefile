GUESTS_DIR := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
WIT_DIR := $(abspath $(GUESTS_DIR)/../../../../../../wit/crowbar-extension@1)
BUILD_DIR := $(GUESTS_DIR)/build
RUST_WASM := $(BUILD_DIR)/rust.wasm
TINYGO_WASM := $(BUILD_DIR)/tinygo.wasm
TINYGO_WIT := $(BUILD_DIR)/tinygo-wit
TINYGO_STAMP := $(BUILD_DIR)/tinygo.version
TINYGO_GO_TOOLCHAIN ?= go1.25.5
CARGO_TARGET_DIR ?= $(BUILD_DIR)/rust-target
export CARGO_TARGET_DIR
RUST_CORE := $(CARGO_TARGET_DIR)/wasm32-unknown-unknown/release/rustguest.wasm

.PHONY: all rust tinygo clean force

all: rust tinygo

rust: $(RUST_WASM)

tinygo: $(TINYGO_WASM)

$(RUST_WASM): $(wildcard $(GUESTS_DIR)/rust/src/*.rs) $(GUESTS_DIR)/rust/Cargo.toml $(wildcard $(WIT_DIR)/*.wit)
	mkdir -p $(BUILD_DIR)
	cd $(GUESTS_DIR)/rust && cargo build --release --locked --target wasm32-unknown-unknown
	wasm-tools component new $(RUST_CORE) -o $@

$(TINYGO_STAMP): force
	mkdir -p $(BUILD_DIR)
	tinygo version | cmp -s - $@ || tinygo version >$@

$(TINYGO_WASM): $(TINYGO_STAMP) $(wildcard $(GUESTS_DIR)/tinygo/*.go) $(GUESTS_DIR)/tinygo/wit/world.wit $(wildcard $(WIT_DIR)/*.wit)
	mkdir -p $(BUILD_DIR)
	cd $(GUESTS_DIR)/tinygo && GOTOOLCHAIN=$(TINYGO_GO_TOOLCHAIN) go tool wit-bindgen-go generate -w extension -o gen -p crowbar.invalid/tinyguest/gen "$(WIT_DIR)"
	mkdir -p $(TINYGO_WIT)/deps/extension $(TINYGO_WIT)/deps/cli
	cp $(GUESTS_DIR)/tinygo/wit/world.wit $(TINYGO_WIT)/world.wit
	cp $(WIT_DIR)/*.wit $(TINYGO_WIT)/deps/extension/
	cp -r "$$(tinygo env TINYGOROOT)"/lib/wasi-cli/wit/deps/* $(TINYGO_WIT)/deps/
	cp "$$(tinygo env TINYGOROOT)"/lib/wasi-cli/wit/*.wit $(TINYGO_WIT)/deps/cli/
	cd $(GUESTS_DIR)/tinygo && GOTOOLCHAIN=$(TINYGO_GO_TOOLCHAIN) tinygo build -target=wasip2 -no-debug -o $@ --wit-package $(TINYGO_WIT) --wit-world guest .

clean:
	rm -rf $(BUILD_DIR) $(GUESTS_DIR)/tinygo/gen
