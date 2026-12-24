FINISHED fd34b8b05
2026-12-24T17:25:58Z

Branch claude/ext-mv1, last commit fd34b8b0514e87e7aea2b9f01bbf73321f4f97e6 (12 commits on 886360d03f). No PR.

## OPEN, needs your decision (left out whole, per LEAD.md)
1. api/internal/app/repository/folder/internal/command/place/put.go:45 (keepingParent): a thread that is already a sub-thread (including one dropped onto a branch or repo row) keeps its thread parent when moved into a user folder, so it stays where it was on screen. TestPlaceThread_AMovedSubThreadKeepsItsParent asserts this on purpose. Should a user's drop into a folder detach it? That needs a way for a move to say "no parent".
2. app/desktop/crates/webview/src/backend/native/linux/dialog/menu_popping.rs:20: Move to... is a native popup, so it scrolls within the screen, not inside the window. Scrolling inside the window needs a menu drawn by the shell. The list is now short (real places only). Do you want the drawn menu?

## Faults: cause, fix, test that failed first
1. 500 on a plain thread move. Cause: the desktop sent no requestId. Fix: it sends one; the engine answers 400 "requestId is required" when a move that changes directory has none (in-place reorders still need none). Tests: TestMoveThread_ARequestedMoveNeedsItsRequestID, a_thread_drop_patches_its_placement_in_its_space, flow UF-TRE-14 (500 on base).
2. Branch drag does nothing. Two causes found. (a) The folder PATCH called git's reparent without the Space root, so git could not run in the repo: 403 "working directory is outside the allowed roots" (seen as a toast in the base app). Test: TestMoveFolder_RunEffectCallsOnlyTheThenAction; UF-TRE-14/15 (403 on base). (b) A release in the bottom band of an open row redirected to its first child and was then silently discarded: highlight, no request, no toast. Test: a_release_below_an_open_row_lands_as_its_first_child. I cannot say which one you hit. One first drag in the base app, right after closing the new-thread overlay with Escape, also did nothing; not explained, not reproduced.
3. Thread vanishes into an unchecked-out branch. Cause: the drop named the row's hidden draft thread. Fix: the desktop refuses with develop's text. Test: a_thread_is_not_moved_into_a_branch_that_is_not_checked_out.
4. Moved row hidden. Cause: nothing opened the new parent. Fix: a successful drop reveals the row. Test: a_drop_shows_where_the_row_went_once_the_daemon_takes_it.
5. Internal text on another repo. Cause: as 2(a) for the text; nothing in the desktop knew repos for the highlight. Fix: such targets are not highlighted and the drop says "A row stays in the project home or the repo it belongs to" (toast titled Move). A user folder is no longer offered moves into or out of a branch, which the engine always refuses. Tests: drops_follow_the_placement_rules, a_drop_into_another_repo_says_where_a_row_stays.
6. Move to... listed everything. Fix: only places the row can go, without its current parent and without unchecked-out branches, named "repo / branch or folder path". Test: move_targets_are_the_places_the_row_can_go_named_by_their_path. In-window scrolling: open item 2.
7. Request comparison (static read of every daemonapi Call and its handler; also pair and terminals):
   - PATCH /v1/spaces/{s}/threads/{t}/placement | requestId missing | 500. Fixed (fault 1).
   - DELETE /v1/permissions/{ext}:{capability} | "/" in capability not encoded | Revoke 404s for use: grants. Fixed.
   - No other body, query, method or path mismatch: spaces, folders, threads, decorations, operations, ext actions, extensions, permissions, settings, providers, access, clients, pair, system browse, slots, documents, files, lsp, hello, terminals.
   - Requests made by web pages inside the app were not audited. No shared request-body fixtures exist (testdata/wire.json covers daemon output only), so no body tests were added that way. Flows added: UF-TRE-14 (API) and UF-TRE-15 (desktop shell drags). Both fail on the base.

## Table (real app under Xvfb + xfwm4, real git repos, on fd34b8b05, by drag)
| target | plain thread | branch thread |
| unlocked branch | moved, under it | rebased onto it |
| locked branch | moved, under it | rebased onto it |
| branch held by the repo checkout | refused: "That branch hasn't been checked out yet — try again once it has" | refused: "git: That branch hasn't been checked out yet — ..." |
| same, after Detach | moved, under it | refused by git with the same text (known on this base, fixed elsewhere) |
| another branch thread | moved, under it | rebased onto it |
| user folder | moved | moved (parent branch unchanged, no rebase) |
| repo row (from the folder) | moved, under the repo | moved back |
| other repo row | refused: "A row stays in the project home or the repo it belongs to" | same |
| other repo's branch | refused, same text | same |
In every successful case the row stayed visible and selected.
Move to... (all passed): branch thread to locked branch, unlocked branch, user folder; plain thread to locked and unlocked branch.

## Checks on fd34b8b05
- go build and vet (noEmbed; +testhooks; +roundtrip): pass
- go test -race, changed packages and dependents: pass (64 packages ok, 0 FAIL)
- golangci-lint --new-from-rev= on changed packages: 0 issues
- make deadcode: clean, run with the local Go 1.27.5 (with GOTOOLCHAIN 1.26.10 deadcode could not load packages: mixed Go versions)
- flows lint and registry: pass; all UF-TRE and UF-THR flows, API and shell: pass
- cargo fmt, check, clippy -D warnings, test --all-features, GUI tests step, machete: pass
- make wire-check: pass
- check-rust-rules (store, sidebar, sidebarview, daemonapi), check-cycles: 0 findings
- rabbyte go/comments/folders on changed folders: 0 findings; rabbyte tree api: 2 findings, identical on the base

## Review (separate Sonnet subagent, one re-review)
Found 2: a branch filed in a user folder counted as its own repo; a user folder was offered moves across branches. Both fixed in fd34b8b05. Re-review: no real faults.

## Other faults seen, not fixed
- The engine and web client still accept a plain thread into an unchecked-out branch or another repo; only the desktop refuses.
- Retry and rename of an extension's folder also call rule.FolderCall without the Space root (retrial/folder_retrier.go:36, naming/folder_renamer.go:82).
- git's refusals "child has children", "workspace is locked", "workspace has a working chat" read as internal (extensions/git).

## Choices made
- The home-or-repo rule follows develop (a repo thread cannot go to the Space home either) and lives in the desktop only: existing engine tests expect thread moves across those.
- Git's refusals keep their "git: " prefix.
- Flow registry counts went up by the two new flows.

## Not run
Full flow suite (only TRE and THR), web checks (no web change), cargo doc and cargo deny, macOS.

The status heartbeat loop was stopped by its 2 h background limit at about 17:25 UTC, at the end of the run.
