FINISHED 6f251cd65e (03:39 note 1-3; crowbar 1080, sidebarview 623, store 629, ignored GUI 9, clippy, rules 0, check-standards clean)
2026-12-25 03:53 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 new-thread text lost | composers are not saved and each got a random draft id, so stored text was orphaned | 5d94977ab | draft_reads.rs, draft-thread.test.ts | yes: kept after closing the composer and after a restart | pushed |
| 2 queued messages stop on tab close | queue is memory of the chat page | - | - | - | issue #311 |
| 3 browser new window / address bar | no new-window handler; address only from page loads | pushed | browsing.rs, page_reports.rs | yes: new tab beside, pushState followed | pushed; macOS pushState open (note) |
| 4 divider position lost | chat_share was #[serde(skip)] | pushed | pane_group.rs | yes: kept after restart | pushed |
| 5 Ctrl+B / Ctrl+N | Ctrl+B stays as macOS (lead). Sidebar toggle unlisted; Ctrl+N reopened the menu already open | pushed | keybindings.rs, ide_menu.rs | yes: listed; Ctrl+N opens the composer | pushed |
| 6 UI font size | fixed pixel sizes in the native shell | 873d3ab6e | appearance_settings.rs (written with the fix, not seen failing first) | yes, at 24: settings and sidebar | pushed; files panel and pop-out windows: done by JC |

## Fault 2 design (A, the engine owns the queue) - for the owner to decide, nothing built
Today: app/panes chat-outbox holds the queue in the chat page's memory; the daemon only accepts a prompt it can deliver now (chat_busy otherwise). Unsent items are copied to prompt stashes, nothing sends them once the page is gone.
- Stored: the thread's prompt ledger (the store that already keeps prompts by request id), a new status "queued" holding text, provider, model, effort, request id, order. No second store.
- Accept: POST prompt while a turn runs records "queued" and answers accepted; same request id is a no-op (existing replay guard).
- Drain: the engine sends the oldest queued entry when the turn ends (where the settler marks the turn done). Provider moments that accept a prompt mid-turn (acceptsDuring) move to the engine too. A thread waiting on its terminal holds the queue.
- Edit: take back + send again, as the page does now; no in-place edit.
- Retract: the existing retract call; a queued entry is removed and its text returned, without touching a provider.
- Attachments: files are uploaded before queueing and stored as links inside the text (as now), so the entry carries them.
- Failed turn: the queue stays and drains after the failed turn settles, except session lost / agent not started, where it pauses and each entry shows failed with retry.
- Engine restart: queued entries survive (ledger). Recommended: keep them paused after a restart, so nothing is sent by surprise; retry sends them.
- Second window: the queue travels on the chat feed, so every window shows the same list and can take back.
- Chat or space deleted: queued entries go with the ledger.
- Files: api domain/ledger/prompt, engine/agent/internal/prompt (guard, settler, a new queue package), app/usecase/thread/message, api/route run prompt, feed projection and wire docs; app/panes stores/outbox (becomes a view), feed fold, outbox tests. About 400-600 product lines and as many test lines; more than one evening's safe work.

## Note: address bar on macOS (fault 3)
Linux follows pushState through WebKitGTK's uri notification. macOS needs a key-value observer on WKWebView.URL: Objective-C code in crates/platform with its own #[expect(unsafe_code)], like every other one there. That is a new lint expectation, so it is not added unasked; without it macOS keeps today's behaviour for pushState (new-window links work on both). May P2 add it?

## To look at on a Mac
Fault 1 and 4 (shared code), 3 new-window links (address bar after pushState is unchanged there), 6 at size 24. No macOS type check was run.

## Review findings on 873d3ab6e (not fixed)
1. Fault 1, introduced by this unit: the draft id is now per place. If a first send is still creating or uploading and New thread is opened in the same place and typed into, the hand-over of the first (draft-thread.ts, typedSince and the clear after it) appends the new text to the first thread and clears it from storage. Proposed fix: move the draft's text to the new chat at showSentThread and drop typedSince; about 30 lines plus tests.
2. New windows are not limited by user gesture in our code. WebKitGTK blocks window.open without a click; WKWebView on macOS allows it by default (Apple's documented default, not verified), so a page there could open tabs on its own. Inside one click a page can open many on both. Choice: keep, or register the handler on Linux only.
Also: pop-out windows and the files panel do not follow UI Font Size (other units' files); macOS pushState as noted above.

## Checks on 873d3ab6e
Passed: cargo fmt --check; workspace clippy -D warnings; cargo test --workspace --all-features; GUI tests (--ignored under Xvfb + openbox); cargo machete; check-cycles on changed crates; rabbyte comments and folders (nothing on P2 files); web: tsc, knip; eslint, prettier and vitest on the draft folder only. check-rust-rules.sh on the whole tree exits 1; 0 of its lines are in files P2 touched. macOS type check NOT done: it fails building an Objective-C helper (no Apple compiler here).
One app test (following.rs, a_follow_up_the_shell_does_not_know...) failed once on the font-size commit before its last fix and passed in every later run.

## Questions for the lead
The two review findings above: fix 1 now? keep new windows on macOS?

## After the lead's 21:42 note
1. Draft hand-over: fixed and pushed, e021d87e2. Failing test first (draft-thread.test.ts); 637 web tests of layout, chat pane and new-thread footer, tsc, eslint, prettier, rule check on the touched files pass. Not seen again in the app.
3 and 4: left as said.
2. New windows: pushed, 0afee2172. macOS: wry tells the handler nothing about a click and turning the WKWebView preference off needs a new dependency, so the handler is registered on Linux only: on macOS a new-window link still does nothing, as before. Linux: one tab per press (mouse, Enter or space), none without one. Tests, clippy and rule check on the touched files pass; not seen again in the app. macOS build of this cfg not type checked.

Full gates passed on 0afee2172 (fmt, workspace clippy, tests, machete, GUI tests); FINISHED is held back for the two faults of the 21:58 note.

## 21:58 note
1. Files, agent pick and footer choices are handed to the new chat at showSentThread, back to the draft on failure: pushed, de694aed6 (tests first; 1759 web tests of layout, chat pane and composer, tsc, eslint, knip, rule check on the touched files pass). One changed expectation: leaving now clears the new chat's holdings, not the draft's. One duplicate test row removed (the function no longer takes the draft).
2. Terminal text: a failed create already brings it back to the draft (test added). NOT covered: the app closing before the create is answered. Recovering on the next start needs a persisted "pending" record beside the draft text, a second copy of that state: should P2 add it?
The background status loop ended at its 2 h limit; status is now pushed by hand at each step and wait.
Full gates passed on de694aed6 (fmt, workspace clippy -D warnings, workspace tests, machete, GUI tests).

## 22:28 and 22:30 notes
Pushed, 04109ff30. The stored draft text is removed only when the create is accepted; no pending record. Failing tests first in draft-start.test.ts (unanswered: still stored; accepted: gone, later typing kept; refused with the pane pointed elsewhere: still under the draft id, newer first). The composer now keeps showing the text while it sends (it no longer empties on Send), and four pane tests were updated to that rule. Typing in a composer still open at acceptance (picture-in-picture) goes to its new thread. Files, pick and footer left as in de694aed6e: they live in page memory, so after a refusal with the page gone they are lost as any unsent files are.
Full gates passed on 04109ff30 (fmt, workspace clippy -D warnings, workspace tests, machete, GUI tests); web: 1762 tests of layout, chat pane and composer, knip, prettier.

## 22:48 and 22:51 notes
1. Web: pushed 278c173a1. A new composer takes the folder's draft id, draft-{space}.{folder}.{parent}.{mode}, so an unsent draft left there is found again; a fresh id only when a composer already shows it or its create is pending. Desktop rule since 5d94977ab: home_draft (draft_reads.rs) always gives the same id for one place, so nothing is unreachable there. ONE DIFFERENCE: the desktop has no fresh-id exception, so a composer opened while a create from that place is still unanswered shows that text until it is accepted. Closing it needs the shell to know a page's create is pending; not done.
2. Pushed 05c7ab8a7: the draft editor is locked while its send is pending.
Tests first; draft and pane tests (262), layout tests with point 1, tsc, eslint, knip pass. In jsdom the paste helper still writes into a read-only editor, so one test asserts the lock by contenteditable=false. One assertion (pip keys reporting "handled") was dropped because a locked editor no longer handles keys.

## 23:01 note
Pushed 7ed188c7e. One store says a draft is being sent (useDraftSendingStore; the pending store is gone), set at the press and cleared on acceptance, refusal or a throw; the new-thread composer choice, the editor lock and the pop-out path read it. The footer's auto-open claim is released when a composer is newly opened on the draft (same effect as releasing at close). 533 layout and chat pane tests, tsc, eslint, knip, ts rules pass. Unlike the earlier fixes these new tests were not run before the change. app/desktop not touched. No full gates and no full rule check after this, as asked.

## 23:15 note
Pushed 3b0215ee3, merged with ext-join first. PlateContent now gets autoFocusOnEditable under autoFocus's condition and its own readOnly prop (the installed Plate ignores the one on Plate for this). Only the new-thread composer passes autoFocus (the pane being active), so the other locked composers do not take focus. Failing tests first: refused start after a remount and by pop-out, cursor back in the composer (the tests drop focus by hand, as a browser does for a non-editable box). End-of-text position is what Plate's edge "endEditor" does; not asserted separately. 1499 layout/draft, pane and composer tests, tsc, eslint, prettier pass; knip passed one edit earlier. Full rule check not rerun.

## 23:37 notes (font size)
Pushed 61d0a6c33 (ext-join merged first). 1: the rotating second line now takes its height and slide steps in the same rems as its line height. 2: tokens_of sends app-ui-scale = UI Font Size / 15, the same formula Crowbar's own pages use, so they get the same number and do not scale twice; no shared token list exists on both sides, so the case is in the existing test. A size change goes through set_theme on sync, pop-outs share the host's look (read in code, not seen).
Search for other clips: by reading only. Space button (32 px, line 28.8 at 24) and search field fit; key caps keep an 18 px line under 19.2 px text but do not clip; nothing else changed.
Checks: sidebarview 612 and app 1048 tests, clippy -D warnings and rule check on the touched files pass. The token test was seen failing first; the sidebar test was not. Not seen under Xvfb, and no full gates after this.

## Web round on d594068fa3 (stopped at 00:19 on the lead's note; WB runs it too)
Passed: panes tsc, eslint, prettier, lint:baselines, knip, lint:doctor, build, bundle budget (boot 568,265 of 570,000; the note expected 568,166); extensions/git/ui tsc, eslint+prettier, knip, 843 tests, build. NOT finished: panes coverage (stopped, no result).

## 00:15 note
1. Pushed 686e3424c: a switcher segment clips and ellipsizes its label inside itself (segments stay equal, so at 24 in a 300 px sidebar "Changes" is cut rather than the pill widening). Test added in tabs.rs; it was not seen failing before the change.
2. Pushed 81fb94716: Review tab labels are one line, cut with an ellipsis inside the pill, pill and badge heights follow the scale, the row may wrap. No test (jsdom cannot measure it). It is extension UI, not the page SDK, so no ui-lock. git ui build, tsc, lint, knip, segmented-tabs tests pass.
3. The dark edges are the IDE tab's focus ring: ideshell pane_strip draws it on the active tab when the input mode is "keyboard" (ringed = mode.rings() && active), as a shadow outside the 30 px tab, and the strip's overflow clip cuts its top and bottom. Not changed; not compared with develop in the running app, and whether a mouse click leaves the mode on keyboard is not checked.
Other pills and segmented controls: not swept beyond these two. clippy and control::tabs tests of ui pass; no full gates, not seen on screen.

## 00:31 note (point 3, IDE tab frame)
Pushed c6c8a7f8c (ext-join e3bd3721f0 merged first). Cause: the strip's scrolling row was exactly as tall as the tab, so what is drawn around the tab was clipped; the row now takes the strip's height. Test failing first (0 px above and below at three rem sizes). Desktop tests: ideshell 50, ui 475, sidebarview 612, crowbar 1050, plus 3 more, all pass; GUI tests 102 pass (run on 3cb332ab2; the later commit only reshapes the new test, ideshell clippy and tests rerun). The main window's tabs (viewtabs) draw no ring shadow, read in code; not changed. Pop-out strip not separately measured. Not seen on screen.

01:03 note, MF bbd937c01b merged as 12c7b54b8c:
- compile and lint errors in its tests fixed; departed-file helpers moved to store/model/editing/departed.rs; one app test split into helpers.
- (1) engine order is thread first, then Folder, but a resync in the store forgot stale rows in random order, so root_of could answer a parent folder or the space root. Fixed: threads leave first (test a_thread_a_snapshot_drops_with_its_folder_keeps_that_folder, red without).
- (2) a save with no baseVersion reached the daemon, which makes missing folders. Fixed: the store reads the file first and saves against its version; a file that is not there is refused (test a_save_without_a_version_after_the_thread_left_makes_nothing_that_is_not_there, red without).
- MF's store tests red without the product change: ..._is_written_where_it_is_on_its_own_machine, ..._is_read_and_saved_against_its_version. ..._is_refused_in_plain_words and ..._came_back_... pass either way.
- GUI: the ignored tests of store and crowbar ran (9 green); the dialog tests are ordinary gpui tests and ran with the crowbar suite. Not seen in the running app.

01:05 note: I read the 00:54 STOP at 01:02, after I had pushed 12c7b54b8c (MF merged). claude/ext-p2 is not reset (that needs a force-push); 2e02873082 on top has the tree of ext-join bf090de7ce, so neither MF's change nor mine is in it. It keeps the other join commits, which a tree equal to c6c8a7f8c2 would have reverted on a later merge. Note for a later merge: bbd937c01b is now in the history of claude/ext-p2, so merging this branch and MF's again would not bring MF's lines back by itself. 12c7b54b8c fixed the resync case (stale Folder rows forgotten before the thread); it did not check the engine's live delta order beyond reading discarding.go.

01:09 note, MF ac43e0f95f (merged locally on 2e02873082, NOT pushed): fmt and clippy green; check-rust-rules 2 findings in MF's save/draft/drafting.rs (fn-count 15/12, nesting at line 225), not fixed yet; tests not run yet.
- BLOCKER, seen with a throwaway store test on paired hosts (not committed): no tree yet -> missing_chats None (good); spaces synced + tree synced empty -> Some([live, draft-1, ""]), so the live thread counts as deleted; after its row arrives -> Some([draft-1, ""]). The shell asks once and closes on the first Some. Whether today's engine can send a tree empty and fill it later I have not established (the tree source sends one snapshot, or "closed" on error).
- (d), not yet proven through the shell: a draft id ("draft-...") and an empty threadId are also reported missing. Composers are not read by the check, but any TAB pane holding a draft id (e.g. a terminal opened beside a new thread) would close.

01:28 note, the 01:07 safe version, dd4923fded (ac43e0f95f dropped, never pushed):
- A chat or file pane restored from the saved layout whose thread is not there once every host has synced shows one sentence instead of loading. Nothing is closed or asked; drafts are not read or changed (the file sentence says any unsaved text is kept). The thread appearing brings the pane back; a host connecting or offline leaves it unchanged. Panes opened after start, drafts, extension views and terminals are never given the sentence.
- "every host", not only the pane's: the layout does not record a pane's host.
- NOT changed: a tab with no saved title still reads "Loading..." above the sentence (seen in the app); its x is the usual one, not clicked in the app.
- Six older keyboard tests had a chat pane whose thread their fake data never listed; the fixtures now list it, no assertion changed.
- Seen in the app: both sentences on a layout naming a thread that does not exist. "Appears later" and "offline" seen in tests only.

01:42 note, 684de4648d:
- gone_view.rs moved beside disabled_view.rs (76ccbc3b59), ext-join 4017050b76 merged.
- A gone pane's tab: file name, else the tab's saved title, else the app's "Untitled chat". It asks GoneView, no second flag. The only other "Loading..." reader of chat titles is this strip; IDE tabs use the file name already.
- Seen in the app: tab reads "Untitled chat" (before: "Loading..."); clicking its x closed it and the view showed "New thread". Saved-title and file-name cases of the label are not covered by a test (only the untitled one, red without the change).

01:59 note, 66c6142d34 (01:42 note):
- The sentence and label now also cover a chat pane whose thread was listed in this window and then left while every host is synced. Not for: never listed (create under way), draft, a host not heard in full, a moved thread, a closing Space (one test each, through the view); a loaded file pane never gets it. Mac-case test red without the change. Label changes at once on leaving and on return (TabBar labels read after on_data_changed).
- "Resyncing after engine restart" has no test of its own; the not-heard-in-full host stands for it.
- In the app: unsaved README.md, Remove, Cancel on both questions (one at once, one when the 5 s undo ran out): chat half shows the sentence, tab "Untitled chat". kill -9 of the engine with a normal thread open: no sentence in frames at 0, 0.5, 1.5, 3.5 and 8.5 s; a new engine started.
- NOT fixed, and against "the file's text stays": the unsaved Markdown pane goes BLANK after Cancel. Same with the notice switched off in a comparison build (which also shows "Loading..."). The text is safe in editor-drafts.json. Looks like the blank Markdown page WB works on (guess, not checked); document-pane-host.tsx not touched.

02:06 note, point 0: panes and shell built from 85d9638327. Unsaved README.md, Remove, Cancel twice: "unsaved readme" visible beside "This thread is no longer here.", tab "Untitled chat". Restart with that home: both halves show the sentence; editor-drafts.json holds the text, but the person cannot read or copy it in the app (by the 01:07 note's choice of the sentence). Copy: no clipboard tool here, not verified. Background tab and pop-out: not checked.
Last round, seen in the app: delete + unsaved + Cancel = sentence + "Untitled chat" (file half was blank before f12689f00d); kill -9 of the engine with a normal thread open: no sentence in frames at 0, 0.5, 1.5, 3.5, 8.5 s.

02:16 note, b74cb9f540, points 1-4 (each test red first):
1. One question for the tree list, draws_as_operation, now decides what is drawn and the height (tree_reason_lines); the tail list is unchanged. THE REASON of a folder's own failure on an extension-owned top folder is readable NOWHERE in the sidebar (the row draws as a plain folder; no icon, menu line or toast found in the sidebar code). The extension's own folder view was not checked.
2. window_lines.rs uses the UI scale itself (test at 24).
3. A tab's saved title names only its first member; the others get the file name or "Untitled chat". "First" is my reading of "the member it belongs to": the layout does not record an owner.
4. is_gone_chat asks client_of_chat first.
GUI tests ran before the last ext-join merge; fmt, clippy, rules and the unit tests ran after it.

02:44 note, 02:17 A and B, 265089c468:
- A: a restored file pane of a gone thread with a kept draft shows that draft in the existing editor (drafts owner unchanged, no new file or element); without one, "This thread is no longer here." Markdown/HTML opens in the SOURCE view (its page cannot load a gone thread). Closing asks; "Don't Save" drops the draft, nothing else does. A real bug found on the way: the view choice ignored the kept key, so Markdown stayed a blank page.
- B: the tab title field was empty because only a moved-out pane ever writes it. The title is now kept per chat pane in the layout params (hex, because a param holds no spaces; first 60 bytes), not in the tab title (renaming a tab is an undo step). Gone tab label: file name, else kept title, else tab title, else "Untitled chat". One existing new-thread test now expects that param.
- Seen in the app: rename to "Alpha plan", type, Remove, Cancel, restart: the source view shows the unsaved text. The kept title in the app is NOT seen yet (the run was before the hex fix; tests cover it). Saving from that pane and Don't Save: tests only for Don't Save, saving not exercised.

02:49 note, 02:43 points, d6c8fc9d5d:
1. B is out; tab naming is as in b74cb9f540.
2. target.preview is set only for a separate preview pane (saved state "preview": markdown|html), a read-only rendering beside a file pane. A file shown as rich view has no preview set, so its kept text shows as source after a restart (the a.md test, red before the view fix); a preview pane of a gone thread shows the gone sentence and holds no text of its own. HTML in a file pane is not separately tested.
3. The store does not keep the last title of a departed thread (departed lists ids only): left for the list.

02:50 note, C (failure reason on a repository's top folder), what I know:
- A folder failure with no operation id on an extension-owned top row is drawn as a plain row: app/desktop/crates/sidebar/src/session/chats/entry/row.rs:82 (draws_as_operation, deliberate, has its own test, added by commit 0a5bcfdff "UI-1"). origin/develop has no such exemption (no owned_root there).
- Ways to get there: (1) the directory stops being a git repository, extensions/git/internal/folder/reconciliation.go:206; the row only offers Remove, and the words "not a git repository" show nowhere in the sidebar. (2) by reading, not reproduced: a busy operation holding the repo folder lapses (engine restart) and is marked failed, api/internal/app/flow/reconcile/internal/expiry/expirer.go:181. Row actions that fail carry an operation id and ARE drawn. Import, clone and branch detach set Failed on branch folders, not the top one. Rename, move and new thread not traced to the top folder. git's own views not checked for the reason.
- Not fixed: removing the exemption is one line, but the operation row's X then drops the whole repository row from the sidebar (local only, plan/mutation/edit.rs local_dismissal). Your call: draw it with the reason and without X, or keep as is.

03:10 note, 02:51 points, 994715f88c (tests only, NOT seen in the app):
1. A kept draft of a gone thread is marked "not compared". When the thread is listed again the file is read and the usual compare/conflict applies; until then a save writes nothing and says "The file on disk has not been compared yet." Tests red without: newer file + no version, deleted file, known version, unchanged file (saves with the read version). A deleted file STAYS unsaveable in that pane: nothing is made, but the existing toast says "Saving will create it again", which is not true here.
   The rule covers these kept drafts only. A live thread's restored draft with no version whose read failed still writes without a base, as before; that is not changed.
2. Panes on one file of a gone thread join by the kept key and share one document; the preview lookup is as before. Red without. The test needed two panes told apart by an extra param, because the layout refuses two identical panes; a host file already joined. Pop-out: not separately tested (same editors object).
3. The existing line for a file gone on disk is a passing toast, "<name> is gone from disk / Saving will create it again." (shell/.../disk/disk_events.rs tell_gone). Its second sentence is wrong for a gone thread, so it does not fit; no other line found.
The worker restarted once during check-standards; rerun, clean.

03:37 note, 03:11 points:
- FIRST, 979252c1a6: a failed thread lists its folder unless that folder itself failed or is being made; a folder never made reads as "moved or deleted" instead of "Folder is empty" (derived from the folder, no new state). Only the file-tree ask and the Files phase use this lookup (folder_setup); Changes, search, "+ File", terminal and pages do not call it. Two older test fixtures called a failed thread with no folder "not there"; they now say the folder failed.
- a-d, 09715937b5: the compare state is kept per file in the editor, not per pane. A missing-file answer ends it (ordinary deleted file: Ctrl+S creates it); any other failed read makes it due again (next change or save); the empty test is gone. Gone pane + live pane on one host file: the live pane is told the file moved, with the gone pane open and closed, and saves normally when unchanged.

03:41 note: the failed-thread case could not be reproduced in the app. A claude binary is installed on this machine and the engine found it even with it off PATH; the model menu offers Claude only. Two threads started that way ran for about half a minute each in the demo folder before I stopped them; neither was a failed start. In both, Files listed README.md and a.txt. Please look at it on the Mac with an agent that is not installed.

03:53 note, 03:39 points, 6f251cd65e:
1. A missing-file answer for a pane not drawn yet leaves the compare open: the first save asks again and tells the person, the next one creates the file. Red without.
2. A failed compare is asked again only by a save or a change of that file, and said once. "Other changes do not re-ask" and "forgotten with its last pane" are red without; the two "asked again on save / on file change" tests are not (they also pass with the old every-change retry).
3. The entry is dropped when no pane shows the file. Red without.
saving.rs write is changed only in an import; saving_as.rs and viewing.rs page_text untouched.
Seen in the app, one line each:
- Failed thread's Files: NOT seen (no way to make a start fail on this machine).
- Kept text: seen. After Cancel it stays in the front pane, and after a restart the source view shows it (not re-seen after the later compare changes).
