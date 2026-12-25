NOT COMPLETE, pushed and green at 5331e7473f: the revision rule is in; saving.rs/saving_as.rs still read the view, and nothing was seen in the app. Session is closing.
2026-12-25T04:09:32Z
Second push 5331e7473f: document.text and document.edit carry the revision of the text the page has; an older one is kept as unsaved text with a disk conflict on the older version (so the save is refused once and warns), and autosave leaves it alone (save/write/disk.rs, one line). Red first on both sides; 1173 crowbar, 96 editorview, 229 panehost, 691 page tests; fmt, clippy, rust/ts rules, check-standards, tsc, eslint, knip, prettier clean. extensions/git/ui/bun.lock repinned (sdk changed): delete .artifacts/pane-sdk/1.0.0 before building. Behaviour to know: after the warning, the next save overwrites, as for a native file. Not driven by a test: autosave over such an edit, and a parked page coming back.
First push 31f9935d96: page_text reads the document for the Rich view (viewing.rs); prepare too. Red first through the shell (watch and Reload), then green; fmt, clippy, 1163 crowbar tests, rust rules, check-standards clean. NOT covered by a new test: page beside a preview (in the shell test the two panes get no shared document; the preview already read the document). saving.rs and saving_as.rs still read the view's copy on a later message, left to the other machine's files. Not yet seen in the running app.
Symlink run: TMPDIR=/dev/shm/l -> /dev/shm/real, so homes, Spaces and repositories were reached through the link (t.TempDir keeps the link path; the harness does not resolve it for them). Working keyring, one after the other, nothing beside. This commit has only the first half of the NG change. No flow here turns a folder into a link after it was added.
UF-GIT-03 under load on ac743bde33: 20 runs (4 streams, 4 CPU burners), 40 cases (api and shell), 0 failures.
Retry flow (UF-PRV-12, api): top level and in a folder: failed start with the "install it" message, Retry while still missing fails with the same message, Retry again, two Retries back to back. Without the fix the first Retry turns the message into "newthread: the owner returned a folder it does not own".
NOT covered: agent installed then Retry, prompt sent once and answered; and the shell surface (row, banner). No flow step can create an executable, and a provider cannot be removed or replaced, so "install" has no way to happen mid-flow. Harness change: a descriptor fixture can now set a nested key (claude-not-installed).

ext-mf 26a3566785: clippy failed (sidebarview header.rs leading_padding took a bool); changed to Option<f32> "traffic lights taken", same assertions. Then fmt, clippy -D warnings, tests of crowbar, panehost, sidebarview (1134, 229, 611) and panehost display tests 4/4 pass. Nothing ran on a Mac.
CMP-03 kill9 run, answer: nothing was sent and nothing was stashed. The daemon came back (engine.log pid 21278, 22:45:49). The composer refused Enter with "You are offline. Your draft is kept; reconnect to send it." and the draft stayed in the box; my restore check passed only because the text had never left it (my mistake, the earlier "it nearly works" reading is wrong).
- A second run waited for the offline notice to go (condition, 60 s): it never went, shell and pane.
- Why I call it the harness: the harness owns the daemon, so the app's own supervisor cannot, and had already given up 4 s after launch (shell.log: "daemon reports pid 20586 but the process we started is 21049", GaveUp). A real install supervises its own daemon.
- NOT proven: that a real install leaves "offline" after its daemon returns. Proving it needs a run where the shell owns the daemon; the harness has no such mode. The person gets a clear message and loses nothing either way.

ext-mf a5ff8cd03e merged and pushed, nothing had to be changed: fmt, clippy -D warnings and tests of crowbar and panehost pass (1133 and 229); panehost display tests under Xvfb + openbox 4/4, the new X11 case included; both new tests fail without their fix. The shell has no ignored GUI test that presses keys (its 5 ignored ones are about files and signals), its key tests run headless. Nothing ran on a Mac.
UF-CMP-03 stash restore, not possible today: the app stashes a message only when its own send fails while it still believes it is online (daemon down: the composer refuses to send and keeps the draft; daemon refuses: recorded with Retry/Edit, not stashed), and the harness can fail calls only on its own client and hooks sockets, not on the socket the app dials, so it needs a new proxy on that socket, which I did not build. Seen reading code, not run: a message still QUEUED is also stashed (chat-outbox.ts stashUnsent), and restoring it from + leaves the queued one in the outbox, so it would be sent twice. Waiting for COMMIT.

| flow | surface | result | cause | wrong | fix |
|---|---|---|---|---|---|
| UF-ONB-01 | api, shell | pass | secret probe failed extension.list | product | edfaba914 (base) |
| UF-EXT-03, 04, 07 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-SET-03, 06 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-GIT-23 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-WIN-03 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-REV-01 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-08 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-CMP-03 | shell, pane | pass | flow used mod+s to stash, removed on purpose by 671093800 | flow | 8d155ce44 |
| UF-EXT-05 | api, cli, shell | pass, both keyrings | uninstall purged secrets through an unopenable keyring | product | E3 c12e959050 (in join) |
| UF-TRE-15 | shell | 60/60, 3 at a time | (1) flow posted the move the drag was making; (2) product stuck "Moving", fixed by MV eebb04313d; (3) harness measured rows while the sidebar slid | flow, product | 8ac453c6ea |
| UF-THR-10, 25, UF-WIN-01, 05 | shell | pass | title no longer keeps the heading mark (6913ffc188) | flow | 11837bec1b |
| UF-CMP-03 stash restore | shell, pane | OPEN | a send the daemon refuses is recorded with Retry/Edit, not stashed; engine-error faults only the hooks socket (hook/internal/proxy/proxy.go:57), so app sends cannot be failed by a flow. Restore from + stays covered by unit tests only | flow/harness | not done |

## UF-TRE-15 stuck row, failing run (times 20:40:44.x, from engine.log)
Row writes are not logged, so the last writer is inferred from timing, not proven.
- .160-.238 trace d4cf15b2: a status refresh walks repo, feature-a (.180-.204), feature-b (.208-.231), ends with `worktree list` at .238
- .209 trace 4HLQ7JAR (the move, the drag's request) starts: `worktree list`
- .218-.233 move: tip of feature-b, merge-base, unmerged check in feature-a
- .238 move: `rebase --onto` in feature-a, exit 0
- .244 move: "ready folders: write feature-a.1: conflict", row stays busy
- between .238 and .244 the move itself also writes the row (Move to the new parent, reparenter.go:152), then release reads and writes it again
- likely other writer: d4cf15b2 publishing its refreshed rows as it ends (.238)
- .345 onward: later refreshes see feature-a under feature/b; none clears busy
- stream.jsonl carries no git.reparent operation and no folder row events

## Heap growth, final (my 40 min run at 10x pace; nothing unbounded found)
Profiled live heap, MB, at min 5..40: 25.9, 20.3, 24.3, 20.8, 31.3, 24.3, 30.8, 32.8. Goroutines: 182, 179, 177, 180, 235, 176, 172, 176 (no new stacks stay).
Growth 40 minus 5 is +5.9 MB, all one site:
| site | MB | owner | bound | after a week |
|---|---|---|---|---|
| x/ansi Parser.SetDataSize, via vt.NewEmulator (workbench/terminal/internal/screen/emulator/vt_emu.go:86) | 4 per emulator: 4,0,4,0,8,4,8,12 | terminal screen | one per live terminal; 37,000 terminal and reconnect cycles did not accumulate them | 4 MB x open terminals |
| all other sites | under 0.6 each, net negative | | | |
- wazero/wacogo about 7 MB: one set per loaded extension, flat. core/logring about 1.5 MB: a ring, flat or lower.
- liveThreads.rememberDeletedLocked: capped by deletedCap (agent/internal/snapshot/store/live_threads.go:129), lower at 40 than at 5.
- Not proven: whether the 3 emulators held at min 40 all belong to still-open terminals. Worth a look by the owner: a 4 MB buffer per terminal is large for a week with many open.
- The soak itself ended FAIL: 1 of 18,761 reconnect cycles, "open stream: dial .../crowbar.sock.hooks: i/o timeout", while 3 app flows at a time ran beside it. The other 93,800 cycles had no failure.


## UF-TRE-15 x60 after the fix (3 at a time, soak running beside)
- 57 pass, 3 fail (runs 2, 14, 30). No "busy"/"Moving" failure.
- All 3: step 19, row of feature/b never "expanded". No `rebase` in engine.log, so no move was started: feature/a stays a ready sibling, no write of its row by a move. Shutdown screenshot shows the pointer resting on "Notes", one row below the target.
- Conflicts: none in the three failing logs (no WARN/ERROR); passing runs keep no logs, so retries cannot be counted.
- Likely cause, not yet proven: rows grow a branch line after they appear, so the drag's end point lands on the next row. The step only waits for the row to exist.


## UF-TRE-15 drag cause, proven from positions (failing run)
- measured before the drag: from (214.5,251), to (204,287); after one redraw: (178.5,238), (176.5,278); settled: (154,230), (154,270). Rows 40 px high.
- so the drop fell on the lower edge of the target or on the row below: no move. The sidebar was still sliding after the space switch (drag.rs/mouse.rs carry() measures the last painted frame).
- fix: `clock.advance: 1s` before each drag (as UF-TRE-09 does). No app change: a person sees the rows they aim at.
- 60 runs after: 60 pass.

## UF-GIT-03 failing run, thread 7a120000-…-000000000909 (the API Retry, step 17; …090a was never reached)
permission.approve is not logged with a time; it is between the first failure (.452-.479) and the retry.
```
23:28:20.452 WARN "app: provision thread" thread=7a120000-0000-4000-8000-000000000909 err="newthread: provision 7a120000-0000-4000-8000-000000000909: newthread: submit git.new-thread of git: Git needs approval in Settings › Extensions"
23:28:20.566 WARN "provision: failed: contract: move thread 7a120000-0000-4000-8000-000000000909 into repo:…/feature-unapproved.1: agent: extension threads: apply move of 7a120000-0000-4000-8000-000000000909: thread: apply move 7a120000-0000-4000-8000-000000000909: thread: move
23:28:20.580 WARN "app: reprovision thread" thread=7a120000-0000-4000-8000-000000000909 err="newthread: reprovision 7a120000-0000-4000-8000-000000000909: newthread: retry 7a120000-0000-4000-8000-000000000909: submit git.new-thread of git: failed: contract: move thread 7a120000-
--- operation history (stream)
 thread   state=pending v=None items=[] err=None
23:28:20.247 operation thread.create 00-8000-000000000909 state=running v=1 items=[] err=None
 thread   state=failed v=None items=[] err=None
23:28:20.479 operation thread.create 00-8000-000000000909 state=running v=3 items=[] err=None
 thread   state=failed v=None items=[] err=None
23:28:20.479 operation thread.create 00-8000-000000000909 state=running v=3 items=[] err=None
23:28:20.580 operation thread.create 00-8000-000000000909 state=failed v=5 items=[('newthread/setup', 'failed')] err=internal
 folder  77-bd19-91ae4467bc03 state={'kind': 'failed', 'reason': 'contract: move thread 7a120000-0000-4000-8000-000000000909 into repo:…/feature-unapproved.1: agent: extension threads: apply move of 7a120000-0000-4000-8000-000000000909: thre
23:28:20.578 operation git.worktree-add f0-90eb-a0cb6a2a1c9a state=failed v=2 items=[] err=internal
 decorations.changed   state=None v=None items=[] err=None
--- log lines of the retry request (trace 38d84a58)
23:28:20.555 "[symbolic-ref --quiet --short HEAD]" cwd=…/repo exit=0
23:28:20.566 msg="provision: failed: contract: move thread 7a120000-0000-4000-8000-000000000909 into repo:…/feature-unapproved.1: agent: extension threads: apply move of 7a120000-0000-4000-8000-0000
23:28:20.574 "[worktree prune]" cwd=…/repo exit=0
23:28:20.578 "[worktree list --porcelain]" cwd=…/repo exit=0
```
Rate on 055932fa30: full run 1 failure; then 10 runs of UF-GIT-03 alone, 0 failures (1 of 11).


## By hand, 0a0827b700, shell (temporary scenario, not committed)
Two threads (alpha, beta), a terminal in each, each typed command appends a word to a file. Then engine kill and restart, then type again.
- Ran: two-beta (before), after-alpha and after-beta (after the restart). The chat box stayed empty and the chat got no new message.
- NOT confirmed 1: "both tabs are there". After the restart, clicking the beta row did not switch from alpha (the same click worked before the kill), so after-beta ran in alpha's terminal and beta's terminal was never seen again. The app is "offline" after a restart in this harness (see the CMP-03 note), so I cannot tell harness from product.
- NOT confirmed 2: one-alpha, typed just after alpha's terminal opened, never ran; most likely typed before its prompt was up, not proven. In earlier runs the same pattern lost or cut the first command once or twice too.
- A person on a real build should check both (two threads with a terminal each, quit the engine, look at both, type in a new terminal at once).

## Findings on d594068fa3 (00:03 UTC)
1. Typed right after opening. First terminal: 21 of 21, second terminal after switching threads: 12 of 12, the pty (replaced by `cat` in raw mode) got every byte and both Enters. Code: input before attach waits in a bounded(1024) channel (terminalview/src/daemon/link.rs:11, session_facts/session.rs:57) and is sent once attached (ptysession/src/daemon/stream.rs send_messages). Read, not measured: a message can be lost if the channel is full, or if it is in flight when the socket drops; after the reconnect attempts run out, the key that asks to reconnect is used up (stream/recovery.rs next_input). So the lines I saw lost earlier were lost after the pty; which part of the shell start-up did it I have not shown. Web terminal: not checked. No fix.
2. Beta/alpha row after kill -9 + restart. With log lines in open_row, on_sidebar_command and open_from_sidebar: before the kill both clicks arrive and switch; after it two clicks log nothing at all. So the pointer event does not land; the open path itself (all local, no wait on the engine) is never entered. The harness reports the click done. No overlay is visible on the screenshot. Keyboard: there is no chord that switches tabs. Not known whether a real mouse is affected: please try it on the Mac (two threads open, kill -9, click the other row).
3. Desktop: backend_status.rs:16 returns Connected as soon as the local link is Live, whatever the supervisor said; the link is applied in shell_view/drive/events/stream/backend.rs:35. Web panes: connection store status, "up" when the stream channel reopens (features/hosts/lib/probe/host-status.ts:19-33, lib/ws/channel/channel-handlers.ts:21-30, retry :83). In my harness the panes' stream to the shell relay kept failing with "Connection reset by peer" after the restart; why the relay does not reach the new daemon is not known. A real kill -9 on the Mac decides it.

## Points 2 and 3, d594068fa3 (00:08 UTC)
2. PROVEN order in one run's log: status CrashLoop, "crash panel up", harness click, "crash panel down". The panel covers the whole window with occlude() (daemon/backend/notice/crash_panel.rs:171-182, drawn at shell_view/pips/window/pip_layers.rs:96) and fades in on the app clock, which the harness does not advance by itself, so it swallows clicks while it cannot be seen. It only exists because the status is CrashLoop, which needs the supervisor to have given up (daemon/backend/status/backend_status.rs:18-19): in the harness it gives up at launch because it does not own the daemon. In a real install one kill -9 gives Recovering, then Disconnected (lines 20-23), no panel. A person sees the panel only after the backend exited 4 times, and then it is visible and meant to block. It goes away once the local link is live again (shell_view/drive/events/stream/backend.rs:78-80).
3. Not dead. After kill -9 and restart the panes showed "offline" and then left it within 20 s, shell and pane surfaces (both required in turn). The relay reads the socket path anew on every connection (app/crates/transport/src/transport/local.rs:46-52); the path is published once at launch (desktop/app/src/daemon/daemon_link/state/link_state.rs:41) and the new engine uses the same path, so nothing cached at launch keeps them dead. NOT explained: in my earlier CMP-03 run they stayed offline for 60 s; I have not reproduced it.

## Typed at once, 20 fresh terminals (d594068fa3, 00:09 UTC)
20 lines sent (93 characters each, typed the moment the terminal was opened), 20 arrived complete with their Enter at a raw `cat` pty.
- In flight when the socket drops: lost. send_messages takes the message from the queue, then sends it (ptysession/src/daemon/stream.rs:86-88); a failed send does not put it back, and a send that succeeds into a socket that is already dead is not noticed (no acknowledgement). Only that one message; later ones wait in the queue for the next connection. Read, not measured.
- The key that asks for the reconnect: used up on purpose (stream/recovery.rs:46-51 next_input), after "terminal disconnected ... press a key to reconnect". Only the first input; what follows is queued.
- develop (9b61273c3) has both: app/desktop/crates/ptysession/src/stream.rs:85 and stream/recovery.rs:43. Not changed.

## Final commit bf090de7ce12d910efe88312f88ed7761e82598b

| run | keyring | result |
|---|---|---|
| 1 | working | bf090de7ce tests="98" failures="0" skipped="0" 00:55:00 |
| 2 | working | bf090de7ce tests="98" failures="0" skipped="0" 01:01:42 |
| 3 | working | bf090de7ce tests="98" failures="0" skipped="0" 01:08:01 |
| 4 | closed | bf090de7ce tests="98" failures="0" skipped="0" 01:14:09 |
| 5 | closed | bf090de7ce tests="98" failures="0" skipped="0" 01:20:02 |

## Final commit ac743bde3379b6c5483fdfac2ba65de740941516

| run | keyring | result |
|---|---|---|
| 6 | closed | ac743bde33 tests="98" failures="0" skipped="0" 01:27:44 |
| 7 | closed | ac743bde33 tests="98" failures="0" skipped="0" 01:33:59 |
| 8 | closed | ac743bde33 tests="98" failures="0" skipped="0" 01:39:52 |
| 9 | working | ac743bde33 tests="98" failures="0" skipped="0" 01:45:40 |
| 10 | working | ac743bde33 tests="98" failures="0" skipped="0" 01:51:28 |
| 11 | working | ac743bde33 tests="98" failures="0" skipped="0" 01:56:56 |

## Handover, data loss in the Markdown page (04:10 UTC). I saw your 03:44 and 03:51 notes late.
Done, on claude/ext-af (5331e7473f, join merged; it builds):
- the page is sent the text the disk holds (viewing.rs page_text reads the Document), watch and Reload;
- document.text and document.edit carry the disk revision; an edit on an older one = unsaved text, disk conflict, older base version, toast; autosave skips it (save/write/disk.rs). Files: editorview document.rs, document/disk/{disk_text,held_version}.rs; app viewing.rs, page_documents.rs, documents.rs, document_request.rs; protocol shell_frame.rs, pane_frame.rs; panehost frames.rs, host_event.rs; panes use-markdown-sync.ts, document-session.ts, shell-rich-editor.tsx, sdk; extensions/git/ui/bun.lock (delete .artifacts/pane-sdk/1.0.0 before building).
No test is red. Checks were run before the last join merge; after it I only built.
Missing: (1) saving.rs write and saving_as.rs save_as still read view.text(cx); (2) tests for two rich pages on one file, and for Save As onto a file open in a rich page; (3) between two rich pages, B editing on text older than A's edit is NOT handled: the revision counts disk takes only, so B's edit can silently drop A's words; (4) after the toast and one refusal the next save overwrites, as for a native file.
Seen in the app: outside change shown in the page: no (not tried). Typing while a script changes the file: no (not tried). Two rich tabs: no (not tried).
