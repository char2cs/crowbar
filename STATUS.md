WORKING job 5 long fuzz
UTC 2026-12-24 15:19:12

Commit under test: 204885cd93c999f278b6dcfd30dbad49090b4b97
- setup done: go1.26.10, rust 1.100.0, tinygo 0.44.0, golangci-lint 2.14.0; tests run as a non-root user
- running: job 1 (race + coverage), job 2 lint/build steps, extension build preparation
- job 1 ended: go test had failures (being re-run alone); merged coverage 92.67 %
- job 3: make verify fails at test-lists (internal/diff/untracked in no list); extkit step failing, under study
- job 1 first run failures were the machine: locked keyring started by dbus-launch, /dev/fuse not open to users; full suite now running again with dbus-x11 removed and /dev/fuse 0666 (as on a CI runner)
- job 2: vet, test names, deadcode, integration tags, migration, builds, golangci-lint all passed
- job 3: extkit passes 3/3 without dbus-launch; verify still fails at test-lists
- job 1 second run: 23344 passed, 0 failed, 37 skipped, coverage 92.69 %
- job 4: passed (349 passed, 1 skip)
- job 5: fuzz running, 11 targets, 4 at a time, about 31 minutes
