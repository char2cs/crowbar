# Handoff: extensions (PR #310)

Written 2026-12-25, 04:00 UTC. **Delete this file before the merge**: the
repository keeps no plan documents (see `CLAUDE.md`).

## Where it stands

- Branch `enhancement/extension-system`, PR #310 (draft) into `develop`. It
  contains all of `develop` up to `9b61273c31`.
- Every planned part is built. What is left is one unfinished fix, a last look
  at the app on a Mac, and GitHub's checks: about 97 %.
- The PR is not ready to merge. The owner merges it, once GitHub's checks are
  green and the list below is done. Nobody else merges, tags or releases.
- Merging to `develop` publishes a public nightly at once.

## Missing before the merge

### 1. Markdown page: typing without a pause can overwrite a newer file (data loss)

Half fixed. An open Markdown page now gets the new text when the file changes on
disk (`viewing.rs`, `page_text` reads the `Document`, not the view's copy). Still
open:

1. The page reports its edits only after 150 ms without a key
   (`app/panes/src/features/editor/markdown/edit/use-markdown-sync.ts`,
   `SINK_DELAY_MS`; each key restarts it). Until then the shell takes the document
   for clean, accepts a newer disk text and its version, and the page's next edit
   is saved over it without a question.
   Rule to build: `DocumentText` carries the document's revision, the page sends
   back the revision of the text it last adopted, and an edit on an older revision
   than the last disk text is kept as unsaved text with a disk conflict and the
   older base version. The save then asks, as for every other file. No timer, no
   second copy of the text. The same rule holds between two pages on one file.
2. `saving.rs` (`write`) and `saving_as.rs` (`save_as`) still read the view's copy
   (`EditorView::text`). They should read the `Document`. No loss is known from it
   today. If `EditorView::text` then has no user, delete it.
3. Tests missing: two rich pages on one file (an edit in A reaches B with A's
   newest text); Save As onto a file that is open in a rich page.

Points 1 to 3 are being finished on the temporary branch `claude/ext-af`. At the
time of writing point 1 was written, with tests that fail without it, on the
shell's and on the page's side; its last checks were still running and it was not
pushed yet. If a commit after `31f9935d96` is on that branch, review it, run the
checks below and merge it. If not, build the rule above again.

### 2. See tonight's fixes in the running app on a Mac

All of these pass their automated tests. In a Mac build of `a11bb1c309` only the
first was seen, and there only the display:

- Markdown page: outside changes show at once (seen). Still to see: type and save
  afterwards, two rich tabs side by side, Save As onto an open Markdown file.
- A thread that failed to start: Files lists its folder; also popped out, after a
  restart, and after a Retry that works.
- A failed row: the reason is complete at 250 pt and at font size 24; dragging
  before, after and between failed rows lands where the line is drawn.
- A repository whose `.git` was moved away: the reason under its row, no x,
  Delete Repo in the menu.
- Unsaved text of a deleted thread: readable after quit and start, save, Don't
  Save, and the thread coming back while the file changed on disk.
- A deleted file with unsaved text: told first, then a save creates it again; also
  in a background tab.
- Settings, phone access while the port is taken: the reason under the switch.

### 3. Never seen on any Mac build

- A slow page save that survives a withdrawn extension tab.
- Save As onto a name that cannot be looked at.
- The caret after a refused start; quit during a long worktree setup.
- Quit and start with two terminals after the app was killed.
- Where typing goes after the engine was killed and took the terminal with it.
- Dragging a thread to a repository row and to another Space.
- The new-thread draft toast; a folder dialog above a pop-out.
- Start time and memory of the production build on a Mac.
- The three reports of the owner again: thread on a locked branch after a detach,
  dragging a thread onto a locked branch, the footer that wraps instead of "+1".
- Real work with a real agent. It needs an agent installed and signed in on the
  Mac, which only the owner can do.

### 4. Final checks on the final commit

GitHub's checks have to be green. On `ac743bde33` 42 were green; the red ones had
known causes, and the fixes are in the branch:

| Check | Cause | Fix |
|---|---|---|
| `user-flows` macOS | Spaces opened through a linked folder refused their repositories; slow engine starts | in, 151 of 151 flows through a linked folder on Linux |
| `go-macos` | a race inside the SQLite driver; `/bin/true` in a test | in; the race was never reproduced, so GitHub's run decides |
| `standards` | seven files in a folder | in, clean |
| `rust-build` macOS | never got a runner | run it again |

Only five of the eight Mac jobs run at once. The waiting ones are cancelled after
15 to 20 minutes; restart each with `gh run rerun --job <id>` once its run has
ended. If a Mac job never gets a runner, run it on a Mac and say so in the PR.

What was run already, and when it still counts:

| Check | On | Result | Counts while |
|---|---|---|---|
| End-to-end flows, plain and linked | `7f8ce96128` | 151 and 151 passed | `api/` and `extensions/git` are the same apart from tests |
| Race tests and coverage (floor 92 %) | `7f8ce96128` | not finished; 5 test packages did not compile, fixed since | run again |
| Web app and git UI | `b713cf4b64` | 10,722 and 843 tests passed | `app/panes` is the same; part 1 above changes it |
| Git extension, phone | `b713cf4b64` | passed | `extensions/git`, `app/mobile` are the same |
| Upgrade of a real data folder, also when interrupted | `b713cf4b64` | passed | `api/` and `extensions/git` are the same apart from tests |
| Desktop flows | `ac743bde33` | 98 of 98, six times | run again |
| Desktop unit and GUI tests | `0ae64dfef8` | 5,305 and 102 passed | run again |
| Two hours of load | `ac743bde33` | no error in 270,000 operations; memory grew 2.6 MB in hour 2, limit 1 MB | the owner parked the memory growth |

### 5. Housekeeping

- Delete the temporary branches `claude/ext-*` once nothing in them is needed.
- Delete this file.
- Issue #311 (queued messages stop when their chat tab closes) stays open on
  purpose and is not part of this PR.

## How to check

```sh
make -C api flows-pr                                 # engine, end to end
make -C api flows-app                                # desktop app, needs a display
(cd api && go vet -tags noEmbed ./...)               # compiles every test package
(cd extensions/git && go vet -structtag=false ./...)
tools/scripts/check-standards.sh --changed origin/develop
tools/scripts/check-rust-rules.sh
tools/scripts/check-ts-rules.sh
make wire-check
```

`check-standards.sh` does not compile test packages, so run `go vet` as well.

On the macOS VM (the owner has the access details) everything of ours is in
`~/ext-lab`: `release.sh` builds the production app from the checkout `m` in about
four minutes, `out-a11bb1c309` is the newest build. Never delete `~/ext-lab/src`.
Keep 6 GB free. Only one session may drive the screen at a time.

## Known limits, to be told with the release

Different from `develop`:

- Repositories outside the Space's folder are refused.
- Detach and Import keep unpushed commits.
- A file in an unusual text encoding does not open as editable text.
- The first start after the upgrade can take minutes on a slow machine, with
  progress shown. It needs some free disk space and resumes if interrupted.
- With no client connected, git's background PR checks do not run.
- At most 2,000 files get a git badge. The conflict check needs git 2.38.
- Git's messages are always in English.
- Removing a worktree whose folder was replaced by a link leaves that folder on
  disk; the row goes away and only the log says why.

As on `develop`:

- Commit, merge, reset and switch in a branch folder that was replaced by a link
  to another worktree act on that other one (read in the code, not tried).
- Opening one folder by its link and by its real path gives two Spaces.
- A live thread's old draft without a version is written without a comparison when
  its first read failed.
- A clean file opened with Cmd+O is not read again when it changes on disk.
- The web app at phone size has gaps in touch save and the image view.
- What another program writes in the last instant of a save can be lost.
- A renamed Space folder does not update its file list by itself.
- After a restart the model button can say "Model" until the agent answers.

General:

- The Mac build is for Apple Silicon only and is not notarised.
- The phone's Swift parts are built by GitHub's iOS job only.
- The Markdown page shows lists with pictures, code blocks or tables inside as
  read-only; they are saved unchanged.
- Sign-in pop-ups that need `window.opener` do not work in the built-in browser.
- Each open terminal uses about 4 MB. After an engine crash a terminal can miss
  its last two seconds of output.
- The tab of a deleted thread's file is called "Untitled chat" when the file has
  no name.
