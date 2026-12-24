.PHONY: install dev build test test-coverage lint pane-sdk

install:
	bun install

dev:
	bun run dev $(if $(CROWBAR_DEV_PORT),-- --port $(CROWBAR_DEV_PORT) --strictPort)

build:
	bun run build

test:
	bun run test:coverage

test-coverage:
	bun run test:coverage

lint:
	bun run lint

pane-sdk:
	bun install --frozen-lockfile
	bash sdk-package/build.sh
	bash sdk-package/verify.sh
