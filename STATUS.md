FINISHED b713cf4b646543ede5e38dc5755c3251369f615c: every GitHub-run check passes; only the known crate-wide clippy error on Linux (app/mobile src/app.rs:19)
2026-12-25T03:20Z

| fault | cause | fix commit | failing test | seen in app | state |
|---|---|---|---|---|---|
| 1 review comment anchors | thread held only line numbers | 79aafe827, review points and the lead note of 21:20 up to 42a878485 | review/placement tests, review_service_test.go | extension tests only, not clicked through in the app | fixed |
| 2 phone settings | settings for a sidebar, tab strip and browser pane the phone lacks | ee799cfca | appearance-settings, settings-dialog, mobile-shell tests | 390x844 (dialog and list) | fixed; Keybindings left shown |
| 3 chat list in browser | list existed only as the native phone page | ad2ca9acd, 4f274b149, later: New thread and Settings buttons | mobile-shell.test.tsx | yes, 390x844, incl. size 24 | fixed |
| 4 no-Space splash | browser was sent to the pairing screen, whose controls are native only | ef7be19bf | shell-landing.test.tsx | yes, 390x844 | fixed |
| 5 UI font size | setting reached only the ui-text utilities | 2f12560b6 | theme-tokens.test.ts (token only) | computed sizes in vite | fixed (rows follow too, 7d048e71d); composer text, attachments, breadcrumb, markdown editor left to WB |
| 6 hunt | chat list unreadable (found and fixed, 4f274b149) | - | - | 390x844 and 820x1180 | done; unfixed items listed below |

Left after the hunt (390x844):
1. Edits cannot be saved by touch: Open IDE, Files, open a markdown file, view source, type. Auto Save is off by default and there is no save control.
2. Images do not preview: open a .png; it opens as raw text. There is no image viewer in the web app.
3. HTML preview: open an .html file, press Preview; toolbar and tabs are gone, the way back is Files and picking the file again.
4. The phone IDE screen has no tab strip: several open files are switched only through Files.
5. Markdown preview: tapping a link only offers "Edit link" (markdown editor area).
6. Keybindings stay in phone settings: they work with a hardware keyboard.
7. The web app has no way to add a space, so the empty screen only says there are none.

Lead note 21:41: points 2 and 3 are in 42a878485 (cap 200 bytes per stored line, so an anchor stays near 9 KB; each file read once per listing; resolved threads only when asked: the page shows them, the agent tools need include_resolved or a thread id).
Boot bundle: P1 had pushed it over budget (580535 vs 570000); fixed in 27f19ebcf, now 567347. The join tip at 21:43 measured 584276, so it needs that commit.

Lead notes 21:56 (pushed at e829ed6ae, about 22:22, after the 22:14 due time):
- Cut lines now keep 160 bytes plus a hash of the whole line.
- wire/review test uses a fixed root; internal/review and wire/review pass under TinyGo, errno 52 gone.
- The page's list action places resolved threads because the page shows them, at their line, dimmed: they are asked for.
- Took claude/ext-join's mobile-shell.tsx and test; BrowserChatList dropped.

Lead note 22:24 (extkit), fix e9b2096a2:
- Not a product fault in the review page: the web review tab sends threadId, the desktop page sends folderId and threadId. The seed named neither; {folder.thread} is a thread id and was passed only as a value the service no longer reads. The seed entry now has "threadId": "{folder.thread}".
- make -C extensions/git extkit: failed with the same 14 cases before, passes after (run on 4b9f64288 plus the seed line; join merged once more afterwards).
- Read, not run: a thread outside every folder the git extension owns would give an empty owner and the same error. I expect no diff to comment on there, but I have not tried it.
- OffOn and KillWrite are skipped because extkit would have to reinstall git, which is bundled. KillWrite: the flows-killwrite job builds the engine with gitBundle and runs a branch-out script, with a sample package as the installed subject, so it is not the same check. OffOn: the ext-off variant flows and the storm suite disable the bundled git; I found no job doing extkit's off-then-on check on it.

Freeze checks on a fresh checkout of cd453591b1:

| check | result |
|---|---|
| extensions/git make verify (incl. go test -race and tinygo wasm tests) | pass |
| extensions/git make build | pass |
| extensions/git go test -race ./... | pass |
| extensions/git make extkit | pass (OffOn, KillWrite skipped: bundled) |
| extensions/git golangci-lint (not run by CI) | FAIL: internal/host/folder/port_test.go:335 field failure unused; not a P1 file |
| git UI build, typecheck, lint, knip, test (843) | pass |
| git UI prettier --check . | flags only the built dist/; CI's bun run lint checks sources and passes |
| phone crate cargo test (92 passed, 23 ignored), fmt, check --lib, plugin clippy, icon check | pass |
| phone crate make lint, crate-wide clippy (not run by CI) | FAIL: src/app.rs:19 disallowed std::process::exit from generate_context; app/mobile unchanged by P1 |
| phone web pages, frontend-checks: prettier, eslint, baselines, knip, tsc, build, budget 567755/570000, react-doctor | pass |

No Linux job builds the phone crate (ios-checks is macOS), so the crate was checked with its Makefile targets. Panes coverage is unit WB's.

Lead note 23:15 (terminals), pushed at 498126255, 23:29:
- Cause: nothing called Engine.RestorePersisted outside tests. New step "terminals" after "migrate" and before "app", context.WithoutCancel, a failure is a warning. After "migrate" rather than before as on develop, because legacy terminal sessions are imported during that step here.
- A session whose thread or Space is gone is dropped (row and scrollback).
- (1) internal/internal/engine/terminals_test.go: start, a Space terminal and a thread terminal, stop, start again: both listed under their ids. Red before the fix. Attach, scrollback and directory are not checked there; the engine's restore tests cover them.
- (2) Not tested. The row is written on detach, the periodic flush (when the screen changed), suspend, restore and shutdown, not at creation; develop does the same. A terminal killed before any of those is lost. Nothing new built for it: tell me if you want the row at creation.
- (3) dropped: engine test with an owner that is gone. (4) cap and (5) restored count: the existing RestorePersisted code and its cap tests; the log line is not asserted.
- User flow (UF-WRK): not written. "Typed text goes to the terminal, never to a chat" needs the desktop shell surface, which I have not run here.
- Unused methods: KillForThread, ListSessions (now in export_test.go) and IsCommand removed with what only they used; develop calls none of them.
- Checked: go vet, race tests of the touched packages, golangci-lint on them, rabbyte comments, check-standards on the touched files.

Lead note 23:27, pushed about 23:33:
- A row and scrollback are dropped only when the thread or Space lookup answers not_found; any other error keeps the session, with a warning.
- A created terminal now writes its row at once (SaveCreated), so a crash right after opening keeps the tab; it comes back with a new shell in the same directory and no scrollback until the first flush. Cost: one store write per terminal opened. Command sessions still write none.
- TestEngine_MaintenanceFlushesLiveScreens now expects no scrollback before the flush, instead of no row.
- Real engine check of the crash case: create a Space terminal, kill -9 the engine at once, start again: listed under the same id (status suspended), log "restored=1". Attach and typing were not tried.
- User flow still not written: UF-WRK-09/10 are shell and api flows, and the part that matters (typed text reaching the terminal, never a chat) is on the shell surface, which I cannot run here.

Note 23:30, point 3: scripted against the real engine, a terminal in a plain thread and one in a thread inside a folder: both listed under their ids after kill -9 right after opening, and after a normal stop (log restored=2 each time). Directory, text and attach were not checked in that run; the engine's restore tests cover directory and scrollback. The UF-WRK flow is not written.

Note 23:34, user flow: UF-WRK-09 opens a terminal in a plain thread and in a thread inside a folder before its delete step, and both must still be listed at the end; its existing engine-kill9-deleted variant kills the engine after that step. api/steady and api/engine-kill9-deleted pass; with the "terminals" step removed, api/engine-kill9-deleted fails with an empty list. Two limits of the harness, no new mechanism built: the terminal list answers no directory, so it is not asserted; there is no normal-stop step for the api surface. The shell entries of the flow were not run here.

Note 23:43: Create now writes the row before the session is registered and watched. Test TestEngine_AShellThatEndsAtOnceLeavesNoStoredSession fails without it.

Go checks on a fresh checkout of 579e81961e:

| check | result |
|---|---|
| unit tests -race, shard 0 of 3 | 392 packages ok, 0 failed |
| shard 1 | 400 ok, 1 FAILED: tests/flows/storm/internal/suite (two tests: thread.terminal.create had no storm case) |
| shard 2 | 414 ok, 0 failed |
| merged coverage, witbind left out | 92.7% (floor 92) |
| go vet | pass |
| deadcode | clean, 0 baselined (run with go1.27.5 for tool and go list; with go1.26.10 it could not load packages on this machine) |
| golangci-lint 2.14.0 | pass |
| build noEmbed, noEmbed+gitBundle, testhooks+noEmbed+gitBundle, linux arm64 | pass |
| migration tests -race | pass |

The failure is from the thread terminal binding I added for UF-WRK-09. fd83ebc0e adds the storm case; the storm packages pass with it and it is pushed (c6c3b0125 after merging the join). The full shards were not rerun after it. The builds use go1.26.10; CI pins 1.26.2.

Note 00:28, storm suite: it failed alone and every time, not load: "thread.terminal.create: storm: mutating route has no storm case". The route binding came with my user flow (bb5b3bfab); fd83ebc0e adds the case and is in bf090de7ce.

Freeze checks on a fresh checkout of bf090de7ce:

| check | result |
|---|---|
| extensions/git make verify (with go test -race and TinyGo wasm tests) | pass |
| make build, go test -race ./..., make extkit | pass |
| golangci-lint | pass, 0 issues |
| git UI build, typecheck, lint, knip, test (157 files, 843 tests) | pass |
| git UI prettier --check . | flags only the built dist/; not a CI step |
| phone crate cargo test (92 passed, 23 ignored), fmt, check --lib, plugin clippy, icon check | pass |
| phone crate crate-wide clippy (not run by CI) | the known error at src/app.rs:19 |
| phone web pages: prettier, eslint, baselines, knip, tsc, build, budget 568256/570000, react-doctor | pass |

Nothing changed on the code branch for these checks. Panes coverage is unit WB's.

Freeze checks on a fresh checkout of ac743bde33:

| check | result |
|---|---|
| extensions/git make verify (with go test -race and TinyGo wasm tests) | pass |
| make build, go test -race ./..., make extkit | pass |
| golangci-lint | pass, 0 issues |
| git UI build, typecheck, lint, knip, test (157 files, 843 tests) | pass |
| git UI prettier --check . | non-zero as before, on the built dist/; not a CI step |
| phone crate cargo test (92 passed, 23 ignored), fmt, check --lib, plugin clippy, icon check | pass |
| phone crate crate-wide clippy (not run by CI) | the known error at src/app.rs:19 |
| phone web pages: prettier, eslint, baselines, knip, tsc, build, budget 568212/570000, react-doctor | pass |

Nothing changed on the code branch for these checks. Panes coverage is unit WB's.

Symlinked-Space audit (note 01:43), on claude/ext-join 5c80d5136. Affects folders spelled as the person gave them (the Space root and threads in it). Nothing changed, nothing committed.

| fault | where | what a person with a linked Space sees | develop | proof |
|---|---|---|---|---|
| 1 the left-folder guard misses | api/internal/engine/agent/internal/transcript/admission/folder_limit.go:80-106 (within) | an agent moved to another folder can still edit the one it left: tool paths are real, the left folder is spelled through the link, so no denial | same string compare (ingress/guard.go:48-60); its worktree paths were resolved (worktreepath.go:122), so only linked non-worktree folders there | red |
| 2 tool paths stay absolute | .../transcript/mapper/event/tooldiff/tooldiff_target.go:45 (SessionPath), cwd from ingest_dispatch.go:130 when the event has none | chat shows the full real path, and it does not match workspace-relative paths | not compared | red (function); needs a provider event without cwd, or one whose cwd is spelled through the link while the path is real |
| 3 language-server results outside the workspace | api/internal/engine/workbench/lsp/internal/convert/fileuri/workspace_path.go:27 | a definition or reference answered with the real path opens as an outside, absolute path | same compare (engine/lsp/internal/convert/convert.go:89) | red (function); only when the server resolves links |
| 4 path links in the terminal | app/desktop/app/src/panes/surface/terminals/link/file_target.rs:32 (inside) | clicking a real path printed by a tool opens a host file instead of the workspace file; on a remote host it is refused | new shell, nothing to compare | read only, not run (desktop crate not built here) |

Checked and right: safepath containment (both resolved), content writeTarget, fsevent events translated back to the Space's spelling, inotify watch backends, broker fs jail (matches either spelling), process launcher working folder, extension ownership/reach and folder allocation (both resolved), agent working folder (resolved, as develop), core/paths/self, desktop open/reveal (canonicalize), LSP didOpen, web file-path compares (tree paths, one spelling). Same folder opened by link and by real path: two Spaces, because Space creation has no duplicate check by any spelling (spaces.go Create); none found on develop either, so not counted. Not checked: drag and drop, the folder picker's returned spelling, terminals' folder after a restore beyond that it becomes the real path.

Red tests (temporary files in a scratch clone; `go test -tags noEmbed -run Linked` on the three packages). Each makes base/real, links base/link to it, then:
- package admission: `within([]string{link}, filepath.Join(resolvedReal, "a.go"), "")` should be `link`; got "".
- package tooldiff_test: `tooldiff.SessionPath(filepath.Join(real, "a.go"), link)` should be "a.go"; got the absolute path.
- package fileuri_test: `fileuri.WorkspaceRelPath(link, filepath.Join(real, "a.go"))` should be "a.go"; got the absolute path.

Linked-folder flows (note 01:57), pushed at 47154897f, with NG half 1 (42f38c64c) merged:
- Given: `repo: {..., linked: true}` hands the scenario a symlink to the real repository, so the Space and its repository are opened through the link. Used by UF-GIT-02, UF-TRE-01, UF-REV-01 (these three now run only through the link).
- Red without NG half 1: all three fail at add-repo with 403. Green with it: every api variant passes; the 8 shell and pane entries of UF-REV-01 are skipped here.
- Later link: new step `relink: "${repo.app.path}"` (rename the folder, leave a symlink), used in UF-GIT-10 just before the merge. It passes in all 5 variants both with and without NG half 1, so it is not a red proof; it keeps merge, parent log and status working after the link appears. NG half 2 was not there to test.
- ./tests/flows/... passes (the sandbox package without CROWBAR_FLOWS_FAKES set).

Note 02:04:
- Later link: UF-GIT-10 now asserts, right after relink, git.status branch, parent, merge.parent and merge.merged, and the review's files against its base. Without NG half 2 it is red (merge.parent empty) and without the relink line the same assertions pass. With ext-ng merged (d47debe90 included) all 5 variants pass. This replaces my earlier statement that the later link showed no fault: those checks were missing. It stays red on a join without NG half 2.
- UF-PRV-12: the last step posts one retry. 40 runs, 6 at a time, 0 red. The rule that a second Retry during a running attempt is the same attempt is left to app/flow/newthread/internal/retrial TestRetryRun_ARunningAttemptIsReturned; I did not build a flow that holds an attempt open.

Freeze checks on a fresh checkout of b713cf4b64:

| check | result |
|---|---|
| extensions/git make verify (with go test -race and TinyGo wasm tests) | pass |
| make build, go test -race ./..., make extkit | pass |
| golangci-lint | pass, 0 issues |
| git UI build, typecheck, lint, knip, test (157 files, 843 tests) | pass |
| git UI prettier --check . | non-zero as before, on the built dist/; not a CI step |
| phone crate cargo test (92 passed, 23 ignored), fmt, check --lib, plugin clippy, icon check | pass |
| phone crate crate-wide clippy (not run by CI) | the known error at src/app.rs:19 |
| phone web pages: prettier, eslint, baselines, knip, tsc, build, budget 568214/570000, react-doctor | pass |

Nothing changed on the code branch for these checks. Panes coverage is unit WB's.
