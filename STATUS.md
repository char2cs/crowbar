FINISHED 204885cd93c999f278b6dcfd30dbad49090b4b97

# Release check r2: Go suites, coverage, long fuzz

Commit under test: 204885cd93c999f278b6dcfd30dbad49090b4b97 (enhancement/extension-system). No repository file was changed.

## Short result

Not clean. Three things need attention:
1. The extension manifest parser panics on a 52-byte input (found by an extra fuzz run).
2. `make -C extensions/git verify` fails at `test-lists`, so the extension-git CI job would fail.
3. golangci-lint with api/.golangci.yml reports 5 new issues in extensions/git (CI does not run this lint).

The Go suite passes with 92.69 % coverage, on a machine set up like a CI runner.

Machine: x86_64 Linux, 4 processors, 15 GB. Go 1.26.10 (CI pins 1.26.2), Rust 1.100.0, TinyGo 0.44.0, golangci-lint 2.14.0. Tests ran as a non-root user.

## Jobs

| Job | Exact command (api/ unless said) | Commit | Passed | Failed | Skipped | Duration | Result |
|---|---|---|---|---|---|---|---|
| 1 race + coverage, first run | go test -tags noEmbed -race -count=1 -coverpkg="$COVERPKG" -coverprofile=coverage.out -json ./... (COVERPKG as in ci.yml) | 204885cd9 | 23333 | 13 | 35 | 34m | failed, machine setup |
| 1 race + coverage, second run | same | 204885cd9 | 23344 | 0 | 37 | 24m | PASS, 92.69 % |
| 2 vet | go vet -tags noEmbed ./... | 204885cd9 | ok | 0 | 0 | 2m12s | PASS |
| 2 test file names | bash tools/scripts/check-test-names.sh (root) | 204885cd9 | ok | 0 | 0 | <1s | PASS |
| 2 dead code | scripts/deadcode-check.sh (deadcode v0.54.0) | 204885cd9 | ok | 0 | 0 | 17s | PASS |
| 2 integration tags | go test -tags "integration noEmbed" -count=1 -timeout 4m -json ./internal/api/... | 204885cd9 | 1938 | 0 | 0 | 51s | PASS |
| 2 migration | go test -tags noEmbed -race -count=1 -timeout 20m -json ./tests/migration/... | 204885cd9 | 260 | 0 | 1 | 2m59s | PASS |
| 2 build | go build -tags noEmbed ./cmd/crowbar (with -o outside the tree) | 204885cd9 | ok | 0 | 0 | 4s | PASS |
| 2 cross-compile | GOOS=linux GOARCH=arm64 go build -tags noEmbed ./cmd/crowbar (with -o) | 204885cd9 | ok | 0 | 0 | 1m42s | PASS |
| 2 go-lint | golangci-lint run --build-tags noEmbed (full history fetched) | 204885cd9 | 0 issues | 0 | 0 | 7s cached (3m31s cold) | PASS |
| 3 prepare | make -C api wit-package extkit-package; make -C app pane-sdk; make -C extensions/git pack | 204885cd9 | ok | 0 | 0 | 1m35s | PASS |
| 3 verify | GOFLAGS=-v make -C extensions/git verify | 204885cd9 | - | 1 | - | 20s | FAIL at test-lists |
| 3 verify part: test | GOFLAGS=-v make -C extensions/git test | 204885cd9 | 3647 | 0 | 0 | 2m6s | PASS |
| 3 verify part: wasm-test | make -C extensions/git wasm-test | 204885cd9 | 126 ok packages | 0 | not listed (no -v) | 21m | PASS |
| 3 page | make -C extensions/git ui; bun run typecheck, lint, knip, test (in ui/) | 204885cd9 | 799 (155 files) | 0 | 0 | 1m20s | PASS |
| 3 extkit, as job 3 runs on CI | make -C extensions/git extkit (dbus-x11 removed) | 204885cd9 | 17 result lines | 0 | 2 | about 4m30s, 3 of 3 runs | PASS |
| 3 lint of extensions/git | golangci-lint run -c ../../api/.golangci.yml ./... (in extensions/git) | 204885cd9 | - | 5 issues | - | 43s cold | FAIL |
| 4 extkit Go tests | go test -tags noEmbed -count=1 -json ./tests/extkit/... (with artifacts built) | 204885cd9 | 349 | 0 | 1 | 3m44s | PASS |
| 5 fuzz-long, 11 targets | go test -tags noEmbed -run '^$' -fuzz '^<target>$' -fuzztime 10m -parallel 1 <pkg> (last target -parallel 2) | 204885cd9 | 11 | 0 | 0 | 31m | PASS |
| extra, not a CI job | FuzzParse again with -fuzzminimizetime 1x -parallel 4 | 204885cd9 | 0 | 1 | 0 | 9m27s | FAIL (panic) |

## Lowest coverage, ten packages (second run, paths under api/)

| Package | Coverage | Statements |
|---|---|---|
| tests/flows/soak | 0.00 % | 0/39 |
| internal/app/access/lsp/navigation | 30.77 % | 8/26 |
| internal/app/access/lsp/assistance | 34.62 % | 9/26 |
| tests/flows/budget/activation | 37.10 % | 23/62 |
| tests/flows/shell/internal/double | 43.24 % | 64/148 |
| internal/engine/agent/internal/lifecycle/apiserve | 48.48 % | 16/33 |
| tests/flows/storm | 48.57 % | 51/105 |
| internal/app/access/lsp/tracking | 50.00 % | 13/26 |
| internal/engine/agent/internal/lifecycle/apiserve/startup | 53.73 % | 36/67 |
| internal/engine/agent/internal/lifecycle/apiserve/relay | 53.85 % | 21/39 |

Total: 92.69 % (59931 of 64660 statements), floor 92 %. The total includes test support packages under api/tests, as the CI command does.

## Failures

### A. Manifest parser panics (product)
- Where: api/internal/engine/extension/registry/internal/manifest/internal/world/gate.go:13. yaml.Unmarshal (gopkg.in/yaml.v3 v3.0.1, decode.go:966, merge key) panics with "hash of unhashable type map[string]interface {}". manifest.Parse (manifest.go:12) does not turn it into an error.
- Failing input, file testdata/fuzz/FuzzParse/db061d8f01f84e79:

```
go test fuzz v1
[]byte("<<: &jiU2\r?\r\r ::ii <<:")
```

- Reproduced alone 3 of 3: go test -tags noEmbed -run 'FuzzParse/db061d8f01f84e79' ./internal/engine/extension/registry/internal/manifest
- Effect: HTTP routes have a recovery middleware (internal/api/container.go:106), so an install through the API would likely answer 500. The other callers were not checked and no install was tried.
- The test is right. The product should reject the input with a manifest error.
- Why the CI-style 10 minutes passed: FuzzParse made only 1486 executions there. Its seed is 8 KB and the time most likely went into minimizing. The extra run made about 23 million. The nightly fuzz of this target gives very little cover as written.

### B. extensions/git test-lists (build configuration)
- "test-lists: internal/diff/untracked is in 0 test lists, want 1". Failed 3 of 3 alone.
- Cause: the package was added in 1ca373458 and is in none of WASM_PACKAGES, WASM_GITLESS_PACKAGES, NATIVE_PACKAGES (extensions/git/Makefile:40-42).
- Its tests run natively in `make test` (passed) but never under TinyGo.

### C. Lint issues in extensions/git (code, not a CI gate)
New since the baseline commit of the config (5):
- internal/host/handover/list.go:18 and :37, text.go:18: gosec G103 (unsafe).
- internal/wire/ignore/ports_test.go:280: noctx (exec.Command).
- internal/host/random/imported_names_test.go:107: unused function "handed".

Without the baseline there are 10. The other 5 are in third-party code under ui/node_modules. Files behind WASM build tags may not have been linted.

### D. Keychain failures (machine) - first suite run and first extkit runs
Failed: api/internal TestNew_AnUpdateIsReviewedAcceptedAndRetiresItsSettings and TestNew_AnEnabledExtensionIsServedAgainAfterARestart; secret TestVaultOverSystemKeychain; tests/extkit/race TestStorageRaceOnARealEngine; extensions/git extkit (19 result lines).
- Each failed 3 of 3 alone. Error: "secret: probe: failed to unlock correct collection".
- Cause: with dbus-launch installed and no desktop session, a keyring starts that is locked and cannot prompt.
- With an unlocked keyring the two api/internal tests and the vault test passed 3 of 3. The race test and extkit start the daemon with a clean environment, so they need dbus-launch absent: then both passed 3 of 3.
- Product note to decide on: with a locked keyring the whole extension list fails, not only secret features (internal/app/usecase/extension/installation/install_service.go:34-36, broker/internal/secret/vault.go:45). The vault test treats "locked" as an error on purpose. A Linux user with a locked keyring would see this.

### E. TestRun_LeavesNoServingGoroutineBehind (test, follow-on of D)
- Passed 3 of 3 alone. Failed 3 of 3 when run in one process after the two failing tests of D. Whole package passed 3 of 3 once D was gone.
- Cause: the check reads every goroutine of the process (api/internal/lifecycle_test.go:431-436), so it sees what other tests left. Which goroutine stayed was not identified.

### F. FUSE tests (machine, with a test gap)
Failed: tests/flows/fault/slow (4 tests and 2 subtests), storm/internal/disrupt TestMountSlowServesTheBackingDirectory and TestSlowFileSystemStillGivesOneEffectPerKey.
- Failed 3 of 3 alone with /dev/fuse mode 0600. With mode 0666 they passed or skipped, 3 of 3.
- Test gap: "permission denied" on /dev/fuse is not classed as "FUSE not available", so the tests fail instead of skipping (fault/slow/fs_test.go:34, disrupt/faults_test.go:105 and :252).

## Skips

Job 1, second run: 37 skipped tests (201 packages also have no test files).

| Count | Reason |
|---|---|
| 17 | need a built crowbar (CROWBAR_FLOWS_BIN), flows |
| 3 | need fake provider CLIs (CROWBAR_FLOWS_FAKES), flows |
| 3 | need mount privileges |
| 5 | gated by an environment switch or host: baseline, budgets, kill-write, shell screenshot, real store copy |
| 3 | need a case-insensitive or normalization-insensitive filesystem |
| 2 | gopls not installed |
| 2 | helper processes, not tests |
| 1 | extkit TestPackage needs a package (run in job 3) |
| 1 | system keychain: none on this host (passed separately with an unlocked keyring) |

Job 2 migration: 1 skip (no real store copy). Job 4: 1 skip (TestPackage, see job 3). Job 3 extkit: OffOn and KillWrite skip because they would reinstall a bundled subject.

## Setup differences from CI
- Second suite run and passing extkit runs: dbus-x11 removed, /dev/fuse set to 0666. The task setup had asked for dbus-x11; its presence causes D.
- The first clone was shallow, so the lint baseline commit was missing. History was fetched and lint run again.

## Not run
- go-macos (needs macOS).
- Flow jobs: user-flows, app-flows, versions, kill-at-every-write, storm, chaos (not part of this task).
- The arm64 build was compiled, not executed.
- Skips inside the TinyGo wasm tests were not counted.
