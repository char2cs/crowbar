export PATH := $(HOME)/.bun/bin:$(HOME)/.cargo/bin:$(HOME)/.rustup/toolchains/stable-aarch64-apple-darwin/bin:$(PATH)
export RUSTUP_HOME := $(HOME)/.rustup
export CARGO_HOME := $(HOME)/.cargo

.PHONY: test test-coverage lint

test:
	cd src-tauri && cargo test

test-coverage:
	cd src-tauri && cargo test

lint:
	cd src-tauri && cargo fmt --check && cargo clippy -- -D warnings
	node ios-plugin/scripts/gen-icons.mjs --check

APP := ..
XCODE := xcode
BUILT := $(XCODE)/build
BUNDLE := software.rabbyte.crowbar
DEVICE_TARGET := aarch64-apple-ios
SIM_TARGET := aarch64-apple-ios-sim
RUST := cd $(APP) && CARGO_INCREMENTAL=0 IPHONEOS_DEPLOYMENT_TARGET=26.0 cargo build --locked --release -p phone
XCODEBUILD := xcodebuild -project $(XCODE)/Crowbar.xcodeproj -scheme Crowbar -derivedDataPath $(BUILT)
FLOWS := xcodebuild -project $(XCODE)/Crowbar.xcodeproj -scheme Flows -derivedDataPath $(BUILT)

.PHONY: sim device shell-test flows pages project booted

sim: booted pages project
	cd $(APP) && rustup target add $(SIM_TARGET)
	$(RUST) --target $(SIM_TARGET)
	$(XCODEBUILD) -configuration Release -destination "id=$(SIM)" build
	xcrun simctl install $(SIM) $(BUILT)/Build/Products/Release-iphonesimulator/Crowbar.app
	xcrun simctl launch --terminate-running-process $(SIM) $(BUNDLE)

shell-test: booted pages project
	cd $(APP) && rustup target add $(SIM_TARGET)
	$(RUST) --target $(SIM_TARGET)
	$(XCODEBUILD) -destination "id=$(SIM)" test

flows: pages project
	cd $(APP) && rustup target add $(SIM_TARGET)
	$(RUST) --target $(SIM_TARGET)
	$(FLOWS) -destination "generic/platform=iOS Simulator" build-for-testing

device: pages project
	cd $(APP) && rustup target add $(DEVICE_TARGET)
	$(RUST) --target $(DEVICE_TARGET)
	$(XCODEBUILD) -configuration Release -destination "generic/platform=iOS" \
		-archivePath $(BUILT)/Crowbar.xcarchive -allowProvisioningUpdates \
		$(if $(TEAM),DEVELOPMENT_TEAM=$(TEAM),CODE_SIGNING_ALLOWED=NO) archive

booted:
	@test -n "$(SIM)" || { echo "Name the simulator: make $(MAKECMDGOALS) SIM=<id>"; exit 1; }

pages:
	$(MAKE) -C $(APP)/panes install build

project:
	cd $(XCODE) && xcodegen generate --quiet
