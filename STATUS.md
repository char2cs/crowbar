FINISHED 8cb16f10b
2026-12-24T18:50:24Z

Branch claude/ext-fx3, last commit 8cb16f10b, base c2425e3d6a. No PR. extensions/git not edited (LEAD.md followed).

## Belongs to HG1
1. The repo folder's fs.changed still logs one `deliver fs.changed to git ... resolve working directory` ERROR: extensions/git/internal/folder/reconciliation.go:246-258 refreshes rows whose folder is detached.
2. Route and review chips of a thread whose folder is gone are never released: extensions/git/internal/schedule/internal/place/thread_event.go reacts to created/moved only.

## Faults
1. Four texts when the folder is gone.
   Cause: nothing checked the folder, so exec's chdir failed and read as "program: no such file"; every spawn failure but two became "uncertain" (the toast); the raw chain went into the ledger exit detail; the prompt was settled delivery_failed.
   Fix: render/site checks the folder before anything starts; new spawn/flow NotStarted carries one sentence (folder gone / no permission / program missing 424 / not executable / other) with the cause kept for the log. New code agent_not_started, prompt reason not_started. Panes: no toast, no second text under the message, pill says only "could not start", card holds the sentence, send tray shows it too.
   Failed first: site, fork, failure, carrier, settler, apiproc tests; chat-outbox, user-row, marker-failure, marker-row, send-failure tests.
   Real engine: all four causes read as intended; Retry started a runner once the folder was back.
2. Header named the old place. Cause: header draws the git chip stored on the thread (and the folder's branch on mobile) without the sidebar's "folder is detached" rule. Fix: useFolderGone; route chip and branch not drawn. Failed first: chat-pane-header, thread-branch tests.
3. ERROR lines. Two signals: the removed worktree's own, and the repo's (HG1). Fix for the first: the delivery relay does not fail an fs.changed whose folder is gone by the time delivery fails; events and other failures still error. Failed first: deliver_fact test. Real log: 2 lines before, 1 after.
4. Threads between two repos: NOT changed. Rule: rows of one level sort by order, then kind (folder, owned, chat), then age, id (space-tree.ts, desktop sibling_key.rs; develop's rows.test.ts draws root chats between repo rows by order). The thread keeps order 0 from inside its gone folder, ties with repo 1 (order 0, folder first) and precedes repo 2 (order 1). That follows the rule, though the number was never a position at Space level. Giving such threads the gone folder's slot would need desktop and engine changes.
5. Card cut off. Cause: every top tray tucks 22px under the composer (same CSS on develop); text was never hidden, only the card's bottom edge. Fix: a tray ending in a failure card is not tucked. Measured: card bottom = composer top before (edge under it), 8px above after; desktop, phone, short, 6-line composer. NO automated test: jsdom has no layout and class assertions are forbidden. This departs from develop's look for failure cards.
6. New thread dialog: develop also adds a line on Enter (document editor), so behaviour kept; tooltip now names Cmd/Ctrl+Enter. Failed first: draft-chat-pane test.

## Checks on the last commit
- go build + vet, tags noEmbed / testhooks / roundtrip: pass.
- golangci-lint --new-from-rev= on changed packages: 0 issues. deadcode: clean.
- go test -race -tags noEmbed ./... : 1199 ok, 3 packages fail, none imports a changed package: flows/fault/slow and flows/storm/internal/disrupt (no fusermount on this machine), flows/fake/codex/wire (TestCallsRouteEachAnswerToItsRequest, flaky: passed in one of the full runs). engine/workbench/terminal failed once under load in an earlier run, passed 3/3 alone and in the later full runs.
- flows lint, registry: pass. make flows-pr (all PR flows): pass, 154 run, 0 failures, 5 skipped.
- rabbyte go, comments, folders on changed folders: 0. rabbyte tree api: 2 findings, both in directories not touched (app/model/actionview/prompt, workbench/file/internal/watch/follow).
- wire-check, check-ts-rules, check-test-names: pass.
- Web, on 8cb16f10b: generate:routes, tsc, eslint (second run: the first linted the untracked coverage/ report left by an earlier run; removed), lint:baselines, prettier, knip, lint:doctor, test:coverage (1304 files, 10450 tests; lines 94.94%), build, bundle budget: pass.

## Screenshots (web shell, real engine, stub provider; kept outside the repo)
- Before (card): card bottom edge under the composer, short and 6-line composer, phone.
- After: one card "The agent could not start / This thread's folder no longer exists: <path>", short pill, message with Retry/Edit, no toast; dark and light, 1400px and 390px; program-missing wording; tooltip "Send — Ctrl+Enter".
- No before shots from the base for faults 1, 2 and 6: the first runs that reached the thread already had the fault 1 fix. The desktop chat header (fault 2) and the native sidebar were not seen: the browser shell has neither; fault 2 rests on its tests.

## Reviewer (one Sonnet, one re-review: clean)
Fixed: (1) a folder EVENT of a gone folder was silently acked (now only fs.changed signals are excused); (3) the send tray said "check the connection" if the error beat the ledger rows.
Not fixed, reported below: a live agent in a removed folder; the blank-chat composer tooltip; minor points.

## Other faults seen, not fixed
- A thread whose agent process is still alive when the folder is removed gets no folder check (only a spawn is checked); the send goes into the live process.
- The blank-chat document composer also adds a line on Enter but its tooltip says "Send — Enter" (agent-empty-document.tsx:101).
- apiserve failures other than program missing/not permitted, and prepare failures (descriptor, mcp), still put the internal chain into the failure detail.
- A new-thread draft showed "Git didn't answer - Retry" in its footer after the worktree was removed.
- Any 424 on send is now toast-free; an unrelated one (none found on that path) would show its raw text in the send tray.

## Choices made
- "Not executable", "no permission" use code agent_not_started (422); program missing keeps failed_dependency (424) so start/switch toasts still say "isn't installed".
- The pill no longer repeats the detail for any failed start; history therefore shows only "could not start" once the card is gone.
- A chat header with a gone folder keeps the review (+/-) chip; only route chips are hidden.

## Not run
- make flows-app (desktop app journeys), killwrite, chaos, soak, migration tests, extensions/git tests, Go coverage floor, macOS.
- tests needing fusermount (above).
