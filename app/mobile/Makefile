export PATH := $(HOME)/.bun/bin:$(HOME)/.cargo/bin:$(HOME)/.rustup/toolchains/stable-aarch64-apple-darwin/bin:$(PATH)
export RUSTUP_HOME := $(HOME)/.rustup
export CARGO_HOME := $(HOME)/.cargo

APP := ..
XCODE := xcode
BUILT := $(XCODE)/build
SCHEME := Crowbar
BUNDLE ?= software.rabbyte.crowbar
VERSION ?= 0.0.0
BUILD ?= 0.0.0
DEVICE_TARGET := aarch64-apple-ios
SIM_TARGET := aarch64-apple-ios-sim
PACKAGES = $(or $(shell ../../tools/scripts/phone-packages.sh),$(error phone-packages.sh named no package))
RUST := cd $(APP) && CARGO_INCREMENTAL=0 IPHONEOS_DEPLOYMENT_TARGET=26.0 cargo build --locked --release -p phone
XCODEBUILD = xcodebuild -project $(XCODE)/Crowbar.xcodeproj -scheme $(SCHEME) -derivedDataPath $(BUILT)
STAMP := MARKETING_VERSION=$(VERSION) CURRENT_PROJECT_VERSION=$(BUILD) PRODUCT_BUNDLE_IDENTIFIER=$(BUNDLE)
UNSIGNED := CODE_SIGNING_ALLOWED=NO
AUTOMATIC := -allowProvisioningUpdates DEVELOPMENT_TEAM=$(TEAM)
MANUAL := CODE_SIGN_STYLE=Manual DEVELOPMENT_TEAM=$(TEAM) CODE_SIGN_IDENTITY=$(IDENTITY) PROVISIONING_PROFILE_SPECIFIER=$(PROFILE)
SIGNING = $(if $(PROFILE),$(MANUAL),$(if $(TEAM),$(AUTOMATIC),$(UNSIGNED)))

.PHONY: test test-coverage lint lint-ios sim sim-app sim-test device archive shell-test flows pages project booted

test:
	cd $(APP) && cargo test --locked $(PACKAGES)

test-coverage: test

lint:
	cd $(APP) && cargo fmt --all --check
	cd $(APP) && cargo clippy --locked $(PACKAGES) --all-targets -- -D warnings

lint-ios:
	cd $(APP) && rustup target add $(DEVICE_TARGET) $(SIM_TARGET)
	cd $(APP) && cargo clippy --locked $(PACKAGES) --all-targets --target $(SIM_TARGET) -- -D warnings
	cd $(APP) && cargo clippy --locked $(PACKAGES) --all-targets --target $(DEVICE_TARGET) -- -D warnings

sim: booted pages sim-app
	xcrun simctl install $(SIM) $(BUILT)/Build/Products/Release-iphonesimulator/Crowbar.app
	xcrun simctl launch --terminate-running-process $(SIM) $(BUNDLE)

sim-app: project
	cd $(APP) && rustup target add $(SIM_TARGET)
	$(RUST) --target $(SIM_TARGET)
	$(XCODEBUILD) -configuration Release -destination "generic/platform=iOS Simulator" $(STAMP) build

sim-test: booted
	cd $(APP) && rustup target add $(SIM_TARGET)
	cd $(APP) && CARGO_TARGET_AARCH64_APPLE_IOS_SIM_RUNNER="xcrun simctl spawn $(SIM)" \
		cargo test --locked $(PACKAGES) --tests --target $(SIM_TARGET)

shell-test: booted pages project
	cd $(APP) && rustup target add $(SIM_TARGET)
	$(RUST) --target $(SIM_TARGET)
	$(XCODEBUILD) -destination "id=$(SIM)" test

flows: SCHEME := Flows
flows: pages project
	cd $(APP) && rustup target add $(SIM_TARGET)
	$(RUST) --target $(SIM_TARGET)
	$(XCODEBUILD) -destination "generic/platform=iOS Simulator" build-for-testing

device: pages archive

archive: project
	cd $(APP) && rustup target add $(DEVICE_TARGET)
	$(RUST) --target $(DEVICE_TARGET)
	$(XCODEBUILD) -configuration Release -destination "generic/platform=iOS" \
		-archivePath $(BUILT)/Crowbar.xcarchive $(STAMP) $(SIGNING) archive

booted:
	@test -n "$(SIM)" || { echo "Name the simulator: make $(MAKECMDGOALS) SIM=<id>"; exit 1; }

pages:
	cd $(APP)/panes && bun install --frozen-lockfile && bun run build:panes

project:
	@bash scripts/check-pages.sh $(APP)/panes/dist-panes
	cd $(XCODE) && xcodegen generate --quiet
