.PHONY: install build test test-coverage lint pane-sdk

install:
	$(MAKE) -C panes install

build:
	$(MAKE) -C panes build
	cargo build --release -p crowbar

test:
	$(MAKE) -C panes test
	cargo test --workspace

test-coverage:
	$(MAKE) -C panes test-coverage

lint:
	$(MAKE) -C panes lint
	cargo clippy --workspace --all-targets -- -D warnings

pane-sdk:
	$(MAKE) -C panes pane-sdk
