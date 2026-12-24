FINISHED cb4bc1294c57e29032554c9446dda5dd87344c1d
2026-12-24T17:09:28Z

Lead note of 16:20 UTC read and followed. All five faults are in, each pushed. Last commit: cb4bc1294c57e29032554c9446dda5dd87344c1d on claude/ext-fx1 (base 1c54507ac).
Fault 4 has one open point (see "Open"). To leave fault 4 out whole, drop 3ad753d12 and cb4bc1294; they touch only the migration code.

## Faults

1. Test lists (7304d0e2b)
   Cause: internal/diff/untracked was in no list of extensions/git/Makefile.
   Fix: added to WASM_PACKAGES; its tests use a scripted git and run under TinyGo.
   Failed before: make test-lists ("is in 0 test lists").

2. Review images (a5ef5253b, dada0cb86, c6bb41f4a)
   Cause: nothing in the extension produced old_blob_base64 / new_blob_base64.
   Fix: git.diff view "images" (side, offset) on the existing side reader; the page reads a side only when its row is opened.
   Limit 2 MiB and types png jpg jpeg gif webp svg bmp as on develop; over the limit: "File side too large".
   The desktop app drops page messages over 256 KiB (app/crates/protocol/src/protocol.rs:11), so a side arrives in 180 KiB pieces.
   The git fallback reader now passes --no-textconv (a configured textconv rewrote the bytes).
   Failed before: side/images_test.go, the "images" case in diff/actions_test.go, review-binary-files.test.tsx, image-path.test.ts.
   Checked against the real daemon: modified, added, deleted, two 2 MiB sides (byte identical, largest reply 245848 bytes, 3.3 s), 2 MiB + 1.

3. Thread failure reason (001810c23)
   Cause: engine/agent/internal/thread/starter answered a caller that arrived after a failed delivery with "thread: not pending", or with
   "start: not pending: asynx: validation failed" if it had read "pending" before; newthread/launch recorded that.
   Fix: the starter answers a failed thread with the reason held on its record; a ready thread stays ErrStarted (nothing recorded).
   Failed before: the two new tests in starting_test.go, with both messages above.

4. Durability before "done" (3ad753d12, cb4bc1294)
   Cause: LAYOUT and step.done were fsynced while the step's SQLite WAL, copied files and directory entries were not.
   Fix: before a step is declared done, fsync every file and directory of the home. Skipped: git checkouts, and the main and -shm files of open
   SQLite databases (closing a descriptor on them drops SQLite's locks; their WAL is flushed). synchronous is unchanged.
   Recurring steps run only when they have work, so ordinary boots do not flush.
   Failed before: the two new tests in session/apply_test.go (flush seam present, not yet called).
   Cost: synthetic legacy home, 500 threads, 10000 files, 290 MB, Linux, 3 runs each: 12 steps took 1.3-1.5 s without and 5.7-6.1 s with.

5. UF-NTF-01 (bd43e98e8)
   Cause: toast:0 is the newest toast, whichever it is.
   Fix: toast-said:Sessions reconnect automatically.
   No failing test was written: the change is to the scenario itself. The flow passes in the desktop app.

## Checks on cb4bc1294
- extensions/git: make verify (with wasm-test), make build, golangci-lint: pass, 0 issues.
- ui: typecheck, eslint, prettier, knip, test (809): pass.
- api: build and vet with noEmbed, testhooks, roundtrip: pass. go test -race on changed packages and dependents (180): pass.
  golangci-lint on changed packages: 0 issues. make deadcode: clean. flow lint and registry tests: pass.
- rabbyte go, comments, folders on changed folders and tree api: no findings. make wire-check: pass.
- flows-pr, REV GIT THR PRV VER NTF ONB LIF: 80 cases, 0 failed, 3 shell-only skipped (run below).
  A first run had 18 "engine wait ready" timeouts while the desktop app was compiling; none on the rerun.
- flows-app, all shell journeys: 96 cases, 94 passed; UF-VER-01 and 02 failed for a missing secret-tool and passed once it was installed.

## Open
- Fault 4, power cut in the middle of the migration (present before this unit): per-item checkpoints (not fsynced, but the system may write them
  back) and removals of originals (splitviewdb/step.go:64, drop/drop_step.go:58, threaddata/step.go:56) can reach disk before the step's flush.
  An item could then be skipped on the next boot, or an original be gone while its copy is not on disk. The pre-migration backup is not affected
  by this. Closing it needs a decision: flush before removals (copy all, flush, then remove), and for checkpoints a migration-only
  synchronous=FULL. A full flush per checkpoint would cost minutes on a large home.
- Found, not changed: other git.diff replies over 256 KiB (view "sides" for large files) are dropped by the desktop app the same way.
- An image rewritten while its pieces are being read can show wrong, or as "Image unavailable", until the next change event.

## Review
One separate Sonnet subagent, one re-review.
First pass: (1) 256 KiB desktop limit: fixed. (2) mid-migration ordering: open above. (3) flush test too weak: added a test of which
entries are opened. (4) darwin fsync does not flush the drive cache: the ledger and LAYOUT syncs that follow use F_FULLFSYNC; unchanged.
Re-review: fix of (1) confirmed; one low finding (rewritten image, above).

## Choices
- UI image types narrowed to develop's list: avif, ico, apng, tif, tiff now show as "Binary file".
- Faults 2 and 4 have follow-up commits, because nothing was force-pushed.

## Not run
- Nothing on macOS; the migration packages only cross-compile for it, and the flush cost there is not measured.
- Images were not looked at on screen in the desktop or web app; the page is covered by unit tests, the data by the real daemon.
