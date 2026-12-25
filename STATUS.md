FINISHED 6c196e55b4: case 4 in a flow, B is kept; red (500) with NG's change reverted; A's row goes away with no message
2026-12-25 03:00 UTC
Fixed (fc674871c) Go test: package api/tests/flows/fake/codex/wire, TestCallsRouteEachAnswerToItsRequest, "testing.go:1464: TempDir RemoveAll cleanup: unlinkat /tmp/TestCallsRouteEachAnswerToItsRequest3341949572: directory not empty", no race report, no test assertion failed

CAUSE: TEST fault (not product, not machine). api/tests/flows/fake/codex/internal/testkit/rig.go:74-81: the cleanup cancels the server but does not wait for Serve to return, so a turn can still write its session file while TempDir is removed. -count=20 -race with tinygo tests running beside it: 4 of 20 fail. With the fix (temporary, reverted): 200 of 200 pass. Fix: `stopped := make(chan struct{})` before the `go func` at line 74, `defer close(stopped)` first inside it, `<-stopped` after `inWriter.Close()` in the cleanup. Same code on enhancement/extension-system, not from the join.
FIXED fc674871c: the cleanup now waits on a closed channel for Serve to return. 20 of 20 pass under -race with 8 busy loops; fake/codex/... passes. This is NOT what kept go-tests (0) running: the test is in shard 2 by line number, fails in milliseconds and leaves no process.

BUILD FIXED 4549dbeba (same Go change as b11b088775, which is merged)

Branch claude/ext-jc at 8c962614a (all fixes pushed). claude/ext-join has moved on since (af, sh); not merged, waiting for the final commit.

| check | result | count | duration |
|---|---|---|---|
| wire-check, check-ts-rules, check-rust-rules, check-cycles | pass | 27 crates for cycles | |
| rabbyte comments / go / tree | pass | 621 folders | |
| rabbyte folders | 4 flagged at first run; see table below | | |
| check-standards --changed origin/develop | open: app/panes findings are unit WB's; other findings fixed; not rerun whole | | |
| cargo fmt / clippy / machete | pass | | |
| cargo test (all features) | pass | 5158 passed, 0 failed | 2779s incl. compile, loaded |
| GUI tests (Xvfb + openbox) | pass | 101 passed, 0 failed | 30s |
| clippy platform for aarch64-apple-darwin | pass (type check only) | | 205s |
| go build+vet (3 tag sets), deadcode, flows lint, golangci-lint (changed api packages) | pass | 0 issues, deadcode clean | |
| go test -race (api) | FAIL (1 test) | 1201 packages ok, 1 failed, 225 without tests | 3517s, loaded |
| extension build / ui typecheck / lint / knip / test / prettier (without dist/) | pass on 6edc40c17 | | |
| extension verify on the merged join (8c962614a) | pass | | 2694s, loaded |
| extension build, ui-lock-verify, ui typecheck / lint / knip / test / prettier, golangci-lint on the merged join | pass | 833 ui tests, 0 lint issues | |
| panes tsc / eslint / prettier / knip / doctor / build + budget | pass (before the later merges) | | |
| panes coverage | not finished; moved to unit WB | 6 load failures, 98/98 pass when the 5 files run alone | |
| flows-pr, UF-THR-04/20 | not run; moved to unit FC | | |

| what | cause | join or one side | fix commit | state |
|---|---|---|---|---|
| extensions/git did not compile | detachedRefusal declared twice | join | 6edc40c17 | fixed |
| make verify stops at test-lists | folder/record in no list | one side (base) | d23b7b6df | fixed |
| folder rule flags gradient/themepicker | external crates not in that rule's list | one side (base) | 2ee5667b3 | fixed (lead 18:42) |
| check-standards nogit: legacyhome/records.go RepoID | field name | one side (HX) | d2eb77b78 | fixed |
| folders: platform/tests checked alone | one test file in tests/ | one side (base) | 4acf65dba | fixed; MUST be compiled and run on a Mac |
| TestCallsRouteEachAnswerToItsRequest (tests/flows/fake/codex/wire, shard 2): TempDir not empty | testkit/rig.go:79 cleanup cancels the server but does not wait for Serve to return, so a play can still write a session file while TempDir is removed (confirmed, see top) | one side (test fixture) | fc674871c | fixed |
| Go CI shard 0 running >50 min | not reproduced. Under load ~24 without -coverpkg: chatledger/read 418s (shard 0), chatledger 153s (0), extension/runtime 122s (0); tests/extkit 564s (shard 1) is near the 10 min limit | | | OPEN |

## tests/flows/fault/slow hang (lead 20:11): NOT reproduced, no change made

- Tried: test binary built with -race and the -coverpkg line of ci.yml, /dev/fuse opened to all (restored after). 20 runs of TestSlowFSNeverStallsAnEngineStart on 4 CPUs, 20 on 2; whole package 40 runs on 2 CPUs with 4 busy loops, 20 on 1 CPU. 100 clean, no mount left behind.
- My earlier `go test -race` run did NOT cover these tests: /dev/fuse here is root only, so they were skipped (package "ok 1.071s").
- Hypothesis, unproven: engine/process.go:234 starts the engine with vfork while the test process serves the mount and the engine log (on the mount) is the child's stderr. If forkAndExecInChild's fd shuffle dup3s over a descriptor that is open on the mount, the child sends a synchronous FUSE_FLUSH before exec; a GC stop-the-world (the test sets GC percent 1) then waits for the vfork thread while the FUSE server is stopped. That would also explain that the 10 minute limit cannot end the process. Plain close-on-exec does not do this (the kernel releases the vfork parent first).
- Candidate fix for the owner of the mount, untested: return fuse.FOPEN_NOFLUSH from delayedNode.Open and Create (delayed_node.go), so no close waits on the server.
- The flows with a slow disk (variant/volume/slow_mounter.go, storm/internal/disrupt/faults.go) use the same Mount and start engines from the serving process, so they share any cause found here.
- A mount CAN stay behind: mount.go only unmounts when asked, so a killed test process leaves a dead mount, and a failed Unmount (busy) is returned without a forced or lazy unmount.

## Why chatledger/read is slow (alone, -race: 83s)

TestReadLegacy_NoSingleDamagedCellPanicsOrReachesAnotherChat takes 80.74s; every other test is under 0.3s. It reads the whole legacy home once per table, column and damaged value (read_test.go:206). Slow, not hung.

Other slow packages in my loaded run, without -coverpkg: tests/extkit 564s, extension/runtime/internal/instance 524s, loader 459s, internal/wasi 456s, chatledger/read 418s. Go's default limit is 600s.

## check-standards findings left under app/panes (rule 17, git names outside extensions/git), file: lines

- app/panes/src/__tests__/features/agent/composer/new-thread-footer/new-thread-footer.test.tsx: 254 268 276 285 293 301 317
- app/panes/src/__tests__/features/extension-page/dialog/extension-dialog.test.tsx: 120 133
- app/panes/src/__tests__/features/window/lib/thread-branch.test.ts: 5 21
- app/panes/src/components/sidebar/row/sidebar-row.tsx: 5 7 69 71
- app/panes/src/features/tabs/components/chip/action-chip.tsx: 2 4 14 16
- app/panes/src/features/window/hooks/use-native-files.ts: 5 69
- app/panes/src/features/window/lib/thread-branch.ts: 51


## Lead list from 20:25

| item | state |
|---|---|
| uninstall notice | done, pushed (test failed first; store 611 and app 1107 tests pass, clippy clean, check-standards clean on touched files). Not seen in the running app |
| join broke clippy (D3: panel_loader.rs, hosting.rs) | fixed, pushed |
| 3 first-run focus | fixed, pushed: after clicking in the colour picker and going back, Enter and Escape were dead. Seen in the app under Xvfb before and after |
| 2 pop-out sidebar scroll | fixed, pushed (failing test first; 1109 app tests, clippy, check-standards clean on touched files). Not seen in the running app |
| 1 unreadable folder | fixed for the open folder root (chmod 000 says so, chmod 755 lists again), pushed bb0d4f0a3, seen in the app under Xvfb. OPEN: a subfolder below the root still keeps its old rows |
| 4 undo after rename | fixed, pushed 4fd2e4895, seen in the app under Xvfb (rename, then Ctrl+Z still undoes). Changed unit SH file save/draft/retargeting.rs; editorview untouched |
| 5 file permissions | no change, lead: stays as on develop |


## Not seen in the running app (tests only)

- uninstall notice
- pop-out sidebar scroll

## Other

- Item 1: the desktop now also lists a "modified" path again when it is a listed folder (the daemon reports chmod that way, the root as "."). For a subfolder the 403 is received but its rows stay: it needs a per-folder unreadable mark in ChatPanel and a row for it in the tree.
- Also fixed on the way: clippy failures that came in with the join (panel_loader.rs test type, hosting.rs deprecated alias).
- check-standards --changed origin/develop still reports lines in files other units own; none in files touched here.

## UI Font Size (lead 21:42)

Done and pushed: file rows and names grow with the size, popped-out windows take it too. Failing tests first; sidebarview 609 and app tests pass; clippy and check-standards clean on touched files. Seen in the app at 24 (main Files panel and a popped-out window). A live change is covered by the tests only: in the app it was set in settings.json and the app restarted.

Build readout and the room the sidebar keeps for it now grow with the size (lead 21:47): tests only, not seen in the app.

## Subfolder that becomes unreadable (lead 21:59)

Done, pushed 113638d18 (22:13): one row under the folder, "Crowbar cannot read this folder. / It may have been moved or deleted.", gone once it can be read. Store 622, sidebarview 610, app 1116 tests pass; clippy clean; check-standards clean on touched files. Seen in the app under Xvfb: chmod 000 then 755 on an open subfolder. The new tests could not be run red first for the view part (a new enum variant does not compile until every match handles it). The earlier "OPEN: a subfolder keeps its old rows" notes above are closed by this.

Review of 113638d185 (lead 22:20), both fixed and pushed: a folder first opened while unreadable gets the same row; reading a folder again also reads the marked folders inside it, and unfolding a marked folder reads it. Tests first (the two loader tests failed before the fix; the unfold check is part of an existing test and was not run red on its own). Store 626 tests, clippy, check-standards on touched files clean. Not seen again in the app.

## Shard 0 hang: report (lead 22:37)

PROVEN, fixed, pushed 6d40e0fb6. Test code only.

- Mechanism: the process that serves the FUSE mount starts a child with vfork. While setting up descriptors the child dup3s over a number that is open on the mount, which sends a synchronous FUSE_FLUSH before exec. A garbage-collection stop-the-world then waits for the thread stuck in vfork, the goroutines that would answer the flush are stopped, and neither moves. The test binary cannot end itself at the 10 minute limit for the same reason.
- Test: TestSlowFSNeverStallsAStartThatMovesADescriptor (fault/slow/fs_test.go). A child test process mounts, holds a mount file on the number ForkExec will dup3 onto, runs GC continuously and starts 200 children. Without the fix it stalled in both runs where it ran (killed at 60s, FLUSH the stuck request); with it, 2s, 20 of 20 under -race. A guard aborts the connection and lazy-unmounts, so it cannot hang the suite. No sleeps.
- Fix (a): delayedNode.Open and Create return FOPEN_NOFLUSH, so closing needs no answer from the mount. No test measures flushing. The mountSlow cleanup lazy-unmounts when Unmount says busy, and still fails.
- What is and is not shown: this is a certain way for that package to hang, and fault/slow is in shard 0. It does not show which descriptor layout CI hit; the lead's 20:11 finding was slow.test as the only test program still alive, which fits.
- Not covered: a killed test process still leaves a dead mount (nothing runs its cleanup). The flows with a slow disk use the same mount, so they get the same fix; they were not rerun.

Lead 22:53, done, 659c18309: the guard sets WaitDelay and also has its own bound. WaitDelay alone did not do it: with the fix removed and the abort disabled, the killed child cannot be reaped, so the run lasted until the go test limit. Now the test itself fails after 65s (lazy unmount first); checked once that way. With the fix: 3 of 3 pass, lint clean. That disabled-abort run leaves stuck processes behind until the connection is aborted.

## Draft ids in an owned folder (lead 23:01)

Done, pushed 15c6b9c1a: the store builds and names the draft for (space, folder) (draft_in); New chat no longer copies the space root draft and changes its folder. Store test failed first against the old behaviour. The lead's app-level scenario (two composers) is NOT written: app tests have no way to seed an extension-owned folder. Store 626 and app 1133 tests, clippy, check-standards on touched files clean. Other places: owner_of.rs (gone or switched-off folder) still moves a draft to the space level keeping its old id, inside the store and on purpose so the typed text stays; composing.rs only swaps the id for the held one.

## Retry of a top-level new thread (lead 23:11)

Done, pushed ff99a30f6. Cause confirmed: launch/start.go advance looked up folder "" and refused it; no folder now launches. Failed first, then pass: the launch table case, and through the public API a retry of a failed top-level thread (ends succeeded) and a first start at the top level. newthread/..., flowset, usecase/thread, repository/operation and extension/submit pass under -race; go vet, golangci-lint (new code), rabbyte go clean; no check-standards finding in newthread.
Also read: noteSetup and conclude are harmless with an empty folder; Heard resumes only on a folder change, which a top-level thread never waits for; a retry after an engine restart goes through the same advance. Not run: a retry with claude actually missing in the app (no Mac here).

## Quit (lead 23:19)

Pushed: 0c319ca38 (submitted provisioning and retry work is cancelled in Close before the wait; Close stops waiting at the shutdown deadline), 71e35aa9a (a last "quit" step, closed first: cancel, stop agents, save terminals; agent shutdown is safe to call twice), and the tool usage log line. Race tests of what was touched, go vet, golangci-lint (new code) clean; check-standards has nothing in touched files (it does report api/internal/engine/workbench/terminal/internal/screen/vtscreen/vt_model.go:93,99,106 rule 33, not mine). No file shared with P1.
NOT yet done: the proof that a quit in the middle of a thread creation is finished or marked failed by the next start.
Lead 23:43: join 0a0827b700 merged, both steps kept, pushed 0d3e74fa1. api/internal and internal/internal/... pass under -race, with a new host test: open a terminal, quit, start, it is listed. The tool usage log line is in this push (4c195b23d).

## Rust on d594068fa3 (lead 23:53): check-rust-rules.sh, 7 findings
```
app/desktop/app/src/shell/shell_view/drive/commands/global/shell_commands.rs:1: [fn-count] 13 functions in one file (max 12): split by responsibility
app/desktop/app/src/shell/shell_view/panel/settings/font/preferences/keymap_settings.rs:337: [else] no else: use a guard clause and return early
app/desktop/crates/webview/src/backend/native/macos/dialog/alert_asking.rs:66: [unsafe-home] unsafe outside platform/src/{linux,macos}/: put it behind a safe API there (docs/rust-style.md, Crate layers)
app/desktop/crates/webview/src/backend/native/macos/dialog/alert_asking.rs:79: [unsafe-home] unsafe outside platform/src/{linux,macos}/: put it behind a safe API there (docs/rust-style.md, Crate layers)
app/desktop/crates/webview/src/backend/native/macos/dialog/alert_asking.rs:61: [depth] nesting level 3 inside a function (max 2): extract a function
app/desktop/crates/webview/tests/dialogs/alert_level.rs:1: [test-orphan] only tests/<name>.rs, tests/support/ and tests/fixtures/ are allowed
app/desktop/crates/webview/tests/dialogs/script_dialog.rs:1: [test-orphan] only tests/<name>.rs, tests/support/ and tests/fixtures/ are allowed
```
Cause: all seven come from MF commits (one side, not the joining), and GitHub's rust-lint runs this script, so it blocks the merge:
- shell_commands.rs fn-count 13 and keymap_settings.rs:337 else: a5ff8cd03 (modifier chords).
- alert_asking.rs:61/66/79 unsafe outside platform/ and depth 3: 98a44c698 (observer on window close). The observer belongs behind a safe call in platform/src/macos.
- webview/tests/dialogs/{alert_level,script_dialog}.rs test-orphan: 8122f7570, 8bda4d3e8; only tests/support/ is allowed as a folder.
I can fix all seven (the macOS part only cross-clippy checked, not run); tell me if MF has them.

## Rust rules (lead 23:57): pushed 6450de9ca7
check-rust-rules 0, fmt, clippy (crowbar, webview, platform) clean; cross-clippy for aarch64-apple-darwin clean for platform (with the new CloseWatch and its test). NOT type-checked for macOS: webview (objc2-exception-helper needs an Apple C compiler), so alert_asking.rs and the two moved dialog tests must be compiled on the Mac. webview no longer asks objc2-foundation for NSNotification and NSOperation.
Rest of the round on d594068fa3: fmt, clippy, machete, deny, tests, rustdoc, real-infrastructure, GUI (102) pass; release build running.

## 00:18 UTC, pushed 8faaa886c3
close_watch.rs moved to platform/src/macos/monitor/. check-rust-rules 0, fmt, clippy linux (crowbar, webview, platform) and aarch64-apple-darwin (platform only) clean. crowbar 1146, webview 84, platform 23 tests pass on the merged tree. 6450de9ca7 had one unformatted line in platform/src/lib.rs (the format ran only in my test copy); 8faaa886c3 fixes it.
Round on d594068fa3 complete: fmt, clippy, machete, deny, tests, rustdoc, real-infrastructure, GUI 102, release build (76,243,232 bytes) pass; rules failed (7, fixed above).

## Final Go round on 2c5b36fee9 (lead 00:19)
go test -race -count=3: api internal/app/... and internal, 196 packages ok, 0 failed (177 s); extensions/git status, review/..., host/folder, 12 packages ok. golangci-lint new code (api, extensions/git) 0 issues; deadcode clean, 0 baselined; make wire-check ok.
Not run on 2c5b36fee9: flows, panes, the CI shards. Open: the CI go-tests shard 0 hang is only fixed for the one proven mechanism; a quit in the middle of a thread creation has no restart test from me; webview for macOS is not type-checked here.

## MF 739dc85fa8 (lead 00:23)
It compiled and its tests passed as written; clippy (option_map_unit_fn) and check-rust-rules (depth 3 in the new test) did not, fixed in c80fa9a29f (test only). Without the fix (raise call and call_off_quit removed): only (None, false) fails, the question window is not raised. (None, true), (Some(1), false), (Some(1), true) pass with or without it, and no case presses Cancel on the close question, so call_off_quit is not covered by this test. macOS: not checked, crowbar cannot be cross-compiled here (webview needs an Apple C compiler); MF touched no platform code.

## MF 9535c75b47 take-over (lead 00:33), pushed e1d148b91f
Merged e3bd3721f0 and claude/ext-mf; the one conflict was my own test in closing.rs, dropped in favour of MF's. Fixed: clippy redundant closure (webview linux alert_asking.rs), rules (close_queue tests in one table; quit_on_signal/dismiss/raise moved to closing/question_window.rs with its test; answering.rs test depth). saving.rs 601 lines breaks no rule, not split. give_up_on_pages is skipped for Withdrawn: a_withdrawn_tab_leaves_a_close_waiting_on_a_web_page fails without it, passes with it.
rules 0, fmt, clippy linux (crowbar, webview, platform, ui), aarch64-apple-darwin (platform only), tests 1744, ignored/GUI tests of the four crates 18: all pass. NOT done: macOS webview code of MF is not type-checked (needs an Apple C compiler); MF's own new tests were not checked for being red without their fixes.

## Final commit bf090de7ce12d910efe88312f88ed7761e82598b (fresh checkout, nothing changed)
| check | result |
|---|---|
| check-rust-rules (with --self-test) | 0 findings |
| cargo fmt | pass |
| clippy, linux, GitHub flags | pass |
| clippy, aarch64-apple-darwin | platform crate only: pass. The rest was NOT checked (webview's C dependency needs an Apple compiler) |
| machete, cargo-deny (bans, licenses, sources) | pass |
| cargo test, whole workspace | 5278 passed, 0 failed |
| rustdoc -D warnings | pass |
| real-infrastructure tests | 5261 passed, 0 failed |
| GUI tests (--ignored, Xvfb) | 102 passed, 0 failed |
| release build | pass, 76,246,504 bytes; I found no size budget for it in the repository (the only bundle budget in ci.yml is the panes one, not run here) |

## Document of a removed thread (lead 01:00), pushed e480314272
The host now keeps the last workspace id it resolved for its chat (the document's own reference needs it, so drawing without it was not a small change). Test first, red in both cases: with the chat removed from the entity store the same elements stay on screen and the rich view stays editable. Typing: the old unmount flushed a pending edit to the shell through the editor's cleanup (use-markdown-sync.ts), and now nothing unmounts; the test shows that by the element being the same one, it does not type (jsdom).
Same pattern elsewhere: chat-pane-host falls back to the pane's own workspace id and keeps its composer. buffer-pane-host.tsx has the same return null but no entry imports it (only its test); not touched.
tsc, eslint and prettier on the two files, knip, lint:doctor, tests under __tests__/entries (181), build, bundle 568,256 of 570,000 bytes. Not seen in the app.

## Final commit ac743bde3379b6c5483fdfac2ba65de740941516 (fresh checkout, nothing changed)
| check | result |
|---|---|
| check-rust-rules (with --self-test) | 0 findings |
| cargo fmt | pass |
| clippy, linux, GitHub flags | pass |
| clippy, aarch64-apple-darwin | platform crate only: pass; the rest not checked (needs an Apple compiler) |
| machete, cargo-deny | pass |
| cargo test, whole workspace | 5281 passed, 0 failed |
| rustdoc -D warnings | pass |
| real-infrastructure tests | 5264 passed, 0 failed |
| GUI tests (--ignored, Xvfb) | 102 passed, 0 failed |
| release build | pass, 76,246,568 bytes; no size budget for it in the repository |

## UF-HST-02 api/steady red on ac743bde33 (lead 01:22)
- The red run's engine output is gone (FC's status says so): what the engine said is NOT known, and I did not reproduce it: UF-HST-02 api/steady under three other pr shards, ac743bde33 0 red of 60, bf090de7ce 0 red of 45. It runs only as api/steady in pr mode; net-drop was not run.
- Cause, proven by reading and FC's experiment (held port -> exit 1, "That port is already in use"), not by a red run: the harness took the device port by binding 127.0.0.1:0 and closing it (engine/sandbox/free_port.go), and the kernel hands ephemeral ports (32768-60999 here) to any :0 bind or outgoing connection before the engine listens on it. A restarted engine on the same port has the same window. Not new with 5d3e8999b1: that only changes a start whose context has ended, and the harness sends no signal during a start.
- Fixed in the harness (8326d513fc): the port comes from 10000-29999, which the kernel never gives out by itself, checked free on 0.0.0.0. Test red first. No retry, no longer deadline.
- Also: a failed start now carries the last 4 KiB of the engine log in the error (test red first), so a next red run names its cause.
- engine, variant, storm packages pass; lint and check-standards clean on the touched files. The full flows were not rerun with the new port choice.

## Forced suspects (lead 01:36), engine of claude/ext-join 5c80d5136
| suspect | exit | the engine's line |
|---|---|---|
| chosen port held by another listener, `serve --host tcp://0.0.0.0:P` | 1 | `Error: failed to start: internal: device listener: That port is already in use. Pick another.` |
| second engine on a home whose engine is running | 1 | `Error: Crowbar is already running with this home folder. Quit the other copy, or set CROWBAR_HOME to another folder.` |
| a leftover file at the socket path | none, it serves | `crowbar: ready address=unix://...` |
| SIGTERM during the start | 0 | `daemon: boot interrupted ... context canceled` |

The harness turns exit 1 before the ready line into exactly "start engine: engine: exited before it was ready" + "exit status 1" (engine/process.go awaitReady), so FC's symptom matches the first two. The second cannot have been FC's run: every host of UF-HST-02 starts once, in its own new home, so no earlier engine holds it (read, not from a log). SIGTERM gives no "exit status 1". So the port is the only one left of these, still INFERRED: FC's run kept no log.

## The product (report only)
- Refuses to start as a whole only when the network address is on the command line (`--host tcp://...`): api/internal/internal.go:78 returns the error of exposure.Start(bootExposed); api/internal/core/exposure/exposure.go Start returns it when bootAddress != "". The person on a terminal reads the "That port is already in use" line.
- The desktop app never does that: supervisor/lifecycle/spawn.rs:39 passes `--host unix://...`.
- LAN/phone access switched on in Settings (saved choice): same Start, but it only warns ("could not open the device listener"), keeps the error in Status.Error and the engine starts. In the native shell the Access struct (store/src/store/settings_core/devices/access.rs:19-23) has no error field, so the person sees device connections off and no reason.
- develop does the same in the engine (exposure.go Start and internal.go there are the same logic). I did not check what develop's web page shows.

## Engine start (lead 01:41, job 2), Linux, engine held to 3 cores (taskset 0-2), my 4-shard run beside it, load 17-19 on 4 cores
| start | until "crowbar: ready" | engine CPU | 
|---|---|---|
| new home (3 starts) | 3.0 / 3.3 / 3.8 s | 2.7-2.85 s |
| same home again | 0.34 s | 0.26 s |
| new home, cache/wasm copied from another home (2 starts) | 0.83 / 0.88 s | 0.65 s |
So about 75-80 % of a first start is compiling the bundled git extension's wasm. Not split further: the engine logs no step times; process start, stores and unpacking together are inside the 0.83 s.
a. Harness deadline: 30 s to the ready line (tests/flows/engine/timeouts.go readyTimeout), 60 s health. CI runs 4 shards with 4 workers each (flows default), so up to 16 engines compile at once on 3 cores: 16 x 2.8 CPU s / 3 = about 15 s of pure CPU on this machine's core speed, before anything else those cores do. That the Mac runner passes 30 s from this is my inference; I have not measured a Mac.
b. The cache is <home>/cache/wasm (internal/internal/engine/runtime.go:33, 21 MB, wazero's compile cache). Every flow has a new home, so every engine compiles again. A person's first start compiles once; later starts are warm. The shell does not give up meanwhile: the engine listens before it boots and answers "starting", which supervisor/health.rs counts as waiting with no limit (only unanswered or unreadable probes count, 30 of them).
c. Proposal (not written): the harness starts one engine once per run, then copies its cache/wasm into every new flow home before the engine starts. No product change, no option needed, the 30 s stay. Fewer workers on 3 cores only if that is not enough.

## Warm wasm cache (lead 01:52), pushed 77da39f4f
| flows-pr, 4 shards, 4 workers, held to 3 cores (taskset 0-2) | before | after |
|---|---|---|
| engine starts timed | 164 | 168 |
| longest time to ready | 21.80 s | 9.80 s |
| 95th percentile | 19.94 s | 4.77 s |
| median | 16.52 s | 3.63 s |
| total | 352 s | 235 s |
| red | UF-VER-01, UF-VER-02 | the same two ("no develop build is configured" on this machine) |

- One warm engine per shard process (no lock between processes), its cache/wasm hard-linked into each new home (copy only across file systems). wazero writes an entry to a temp file and renames it, and deletes by unlink (internal/filecache/file_cache.go), so no engine writes into a shared file; a test replaces an entry and checks the source.
- Cost: one extra engine start per shard and 21 MB of disk per shard; nothing per flow on one file system. Same binary only: hosts that run a develop build are not seeded, and the warm engine is the run's own binary.
- Stays really cold in the PR suite: UF-ONB-06 (its main engine). Also left cold: the disk-full and slow-fs variants (own volumes). kill-at-every-write, storm, budget and fault/boot suites build their homes elsewhere and are unchanged.
- Product, deadlines and worker count unchanged. The longest is now 9.8 s against the 30 s deadline here; the Mac runner itself is not measured.
UF-HST-02 api/steady, 60 repeats with the new port choice and the warm cache, 3 other pr shards beside it: 0 red (76 s; the load shards were stopped when it ended).

## WB 60789ce01b, pooled sqlite connections kept (lead 02:14), Linux, both engines side by side, one home each, built with noEmbed only (no bundled git extension)
| | before (60789ce01b~1) | after |
|---|---|---|
| idle 20 s after start: RSS / open db fds (9 files) | 62 MB / 18 | 62 MB / 18 |
| 120 s of API work, 6 clients: RSS peak / peak db fds | 70 MB / 32 | 73 MB / 38 |
| at the end of the work | 70 MB / 32 | 70 MB / 38 |
| 10-40 s later | 68-69 MB, settled | 70-71 MB, settled |
The difference is 2 MB and 6 fds, under your 10 MB. fds are on .db files, so they count connections per file, not WAL. About 52,000 requests each were accepted and 13,000 refused (the same share on both; my load script's doing, not examined).

## Linked TMPDIR (lead 02:14), pushed d280e7abe2
- Fix: the scope has ExpandReported, which spells ${workdir} as a process or git reports it (symlinks resolved, exact string); file `contains` and command `stdout` expectations use it. Paths sent to the engine stay as given, so the linked spelling is still what the product receives. Unit test with a real link.
- flows-pr, 4 shards, TMPDIR a symlink: every case passes except UF-VER-01/02 ("no develop build is configured" on this machine). UF-TRE-07 passes.
- NOT run linked: app flows, shell variants (no desktop build here), kill-at-every-write, storm, soak, extkit. I found no other file or stdout expectation that names a workdir or repo path.
- An earlier linked run of mine showed many 403 "Not inside this Space": it used a stale engine binary (my build had failed on an old published artifact). The valid run has none.

## Discard flows (lead 02:44), pushed ecf648ba39
No product fault found in what was checked. FileCheck has a new `absent: true`.
1. UF-GIT-21 now goes on to discard with consent discard-work-at-risk: the worktree folder is gone, <repo>/.git/worktrees is gone (its only linked worktree, so it is out of "git worktree list"), the main checkout's HEAD is there. Seen red without the discard step (folder still there).
   UF-GIT-17 (refused discard): the worktree's unsaved file and the branch ref are still there. Both checks seen red by inverting them.
   All variants of the two flows: 6 of 6 pass.
2. NOT done: I found no undo time for Discard in the engine: the held action is stored and attempted at once (app/flow/reconcile/internal/stored/stored_removals.go Hold). I saw none in the native shell either (searched, not tried in the app). So there is nothing for an API flow to wait out or undo. If you mean another removal, name it.
3. NOT done: no flow can make a branch creation fail after its worktree exists; the harness has no fault for it.
4. NOT done: the relink step only replaces a path with a link to itself moved aside; pointing it at another worktree needs a new step form. NG's unit tests (d11e7f44c) cover it in the extension.

## Discard of a worktree replaced by a link (lead 02:51), pushed 6c196e55b4
- relink takes a path, or {path, to}: with `to`, the folder is removed and a link to that existing folder is put there. The plain form is unchanged (unit test for both).
- UF-GIT-17 goes on: worktrees feature/linked (A) and feature/kept (B), B has an uncommitted file, A is replaced by a link to B, A is discarded with consent. Green: the call answers 200, the operation succeeds, B's folder, file and .git/worktrees/feature-kept.1 are there. ext variants of the flow ran in the unit/lint sense only: this run was pr mode (api/steady).
- With NG's df9f7e1abe engine change reverted: red, 500 internal "Could not remove feature/linked: validation failed, cannot remove working tree: '...feature-linked.1' does not point back to '.git/worktrees/feature-linked.1'". B was not lost there either: git itself refused.
- What the person gets for A: the row is gone from the tree and there is no message; only the engine log says "a link stands where the worktree was; leaving it and what it points at". The link stays on disk. I did not check A's branch or its git registration.
