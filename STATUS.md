FINISHED final round on COMMIT b713cf4b64: ALL PASS; boot 568214 of 570000; panes coverage 1315 files 10722 tests; git ui 157 files 843 tests; ui-lock-verify ok
2026-12-25T03:02:11Z

| fault | severity | cause | fix commit | failing test | state |
|---|---|---|---|---|---|
| 1 reply attachments editable on touch | S2 | reply used composer controls that ignored read-only | a5d545996 | markdown-message | fixed |
| 2 queue edit replaces typed text | S2 | message loaded over the composer | 8f15b62e6 | use-composer-draft | fixed |
| 3 Plate hooks outside provider | S3 | static task list used the editor marker | 72d8f721d | markdown-message-static | fixed (same error reproduced; original sighting not confirmable) |
| 4 half-answered question lost | S3 | picks lived in card state | eb1b689ec | use-choice-card | fixed |
| 5 wrong text after engine restart | S3 | engine records one resolution for three cases | d2ce854ac | ask-labels, resolved-tray | fixed (says Not answered here) |
| 6 RTL names clipped at start | S3 | no text direction | 5876abd97 | sidebar-row, sidebar-file-row | fixed |
| 7 external link failure silent | S3 | second open path only logged | afdff6979 | markdown-preview-view | fixed |
| 8 slash catalog 409 on new thread | S3 | asked before setup finished | d6b4b9a5a | use-slash-catalog | fixed (unit only) |
| 9 breadcrumb hides file name | S3 | one scrolling row | c64f694b9 | path-breadcrumb | fixed (not seen in the app) |
| 10 locked branch editable on web/phone | S2 | only desktop set the reason | 2e475464e | use-read-only-reason, shown-root | fixed |
| 11 footer select keeps old labels | S3 | choices copied into state | d3cbc5a17 | select-chip | fixed |
| 12 duplicate theme colour store | S3 | own observer | e9b6e74bc | use-editor-appearance | fixed |
| 13 attachment size two formats | S3 | two formatters | 78cce38a2 | attach-staged | fixed (kept the file card form) |
| 14 settings dropdowns stay open | S3 | closed options stay hidden in the DOM | - | - | no user fault (icon theme select not checked) |
| 15 blank-chat tooltip says Enter | S3 | default send key | 33ea9e952 | agent-empty-document | fixed |
| 16 footer after worktree removal | S3 | desktop shell keeps draft on a removed folder | - | - | open: app/desktop |
| H1 queued prompt stuck after late busy answer | S2 | busy reply after the turn-end row | f603cbb65, 043eeb4eb | chat-outbox | fixed |
| H2 highlight/sub/sup/kbd text cannot be sent | S2 | no markdown writer without MDX | 566e3aa18 | chat-composer-plugins | fixed |
| R1 locked explorer unlocked when the lock gives no reason (review) | S3 | truthiness test on the reason | 763b44a16 | file-explorer-tree | fixed |
| L1 app names git concepts (lead note) | - | two icon tables, git names | e2953f473 | existing tests | done |
| L2 source-rule findings in today's fixes | - | - | e0c15a40e | - | done |

## Checks on 5d9e0263d (all exit 0)
- tsc, eslint --max-warnings 0, prettier --check, knip
- test:coverage: 1308 files, 10533 tests passed; lines 94.96, branches 87, functions 93.89, statements 93.35
- lint:doctor: no issues
- build and bundle budget: boot 566495 of 570000 bytes gzip
- check-ts-rules, rabbyte comments, folders, nogit (with allowlist) on app/panes/src: clean
- check-standards.sh as a whole was last run before the fixes to its panes findings; its api RepoID findings are not in this unit

## Review (separate Sonnet agent, then a re-review)
- no high or medium findings
- locked root with empty reason: fixed (763b44a16)
- two html marks on one text (highlight+underline, kbd+code) keep only the outer one: open
- a file name wider than the whole breadcrumb clips without an ellipsis: open, not seen in a browser
- re-review: no new faults

## Open
- 16: the desktop shell keeps the draft on a removed folder (app/desktop footer contributors); not changed
- 3: the same error is reproduced and fixed; the original sighting cannot be confirmed
- 5: exact wording needs the engine to record a separate resolution when the runner is gone
- 8: proven by unit test only; file loading may hit the same 409 window
- 9: not seen in the running app
- 14: icon theme select not checked
- answer drafts of questions settled elsewhere stay in local storage
- engine: chat titles start with "# " (seen with the fake provider, not investigated)
- web in a browser with no project shows only the splash (/add-host draws native chrome only); not compared with develop
- not exercised: new-thread git footer, settings and the phone routes (native shells only), file editor and markdown preview, most of tablet size
- a 409 on POST prompts while queueing is the designed answer, same as develop

Machine and build are kept; watching claude/ext-wb-lead for COMMIT.

## round 2

| item | severity | cause | fix commit | failing test | state |
|---|---|---|---|---|---|
| 1 html marks combined | S3 | mark written from node text | 15ec75088 | markdown-mark-rules | fixed |
| 2 long file name ellipsis | S3 | button and tooltip could not shrink | e91b5b4f7 | none possible in jsdom; seen in Chromium and in the app | fixed |
| 3 settled question drafts | S3 | only the card removed them | 43f606726 | feed-folds | fixed (kept if the resolved row is never loaded) |
| 4 # chat titles | S3 | composer sends a heading, engine took it verbatim | 6913ffc18, f424f5552 | ingest_title | fixed, seen in the app; old titles keep it |
| 5 web with no project | S3 | add-host screen is native chrome only | - | - | same on develop (read, not run): report only |
| 6 iPhone rename capitalises | S3 | native prompt set no typing attributes | d96aa3e84 | DialogsTests (not run: no Swift here) | fixed, NOT built or seen |
| 7 faults 8 and 9 in a browser | - | - | - | - | 9 seen at desktop, tablet, phone; 8 not reachable (footer is native only) |
| 8 H3 file opened from chat shows blank pane | S2 | hidden phone IDE screen claimed the editor | 9954f58e7 | editor-portal-registry | fixed, seen in the app |
| 8 H4 saved mark tags drawn as split blocks | S2 | no reader for the tags | d68cfff61 | markdown-mark-rules | fixed |
| 8 H5 that reader took tags in code as openers (text loss) | S1 | opener matched any node value | 506b0b8e3 | markdown-mark-rules | fixed; pushed before the 20:48 note handing it over was read |
| lead: edited line rewritten with entities | S2 | bold written outside the tag | c6ea60384 | markdown-mark-rules | fixed |
| lead: mark around a picture | S3 | - | 506b0b8e3 | markdown-mark-rules | fixed |
| lead: rule 24 headingMark | - | package var | f424f5552 | ingest_title | done |
| lead: load failures | - | - | - | - | not reproduced: full coverage alone 10532/10532 on 46443f8725; agent-chat-pane 20/20 idle, 20/20 with all cores busy; JC's 6 failures and the signpost one stay unexplained |

## checks and lead 21:18/21:22
- c6ea60384: coverage 1308 files, 10560 tests passed; tsc, prettier, knip, doctor, build, budget, comments, folders, nogit clean; eslint clean when run alone (it crashed beside coverage); check-ts-rules 1 finding (components/layout/draft, not this unit)
- what grew: snapshot-tree and popover chunks (+13.9 kB) through P1's static import of MobileChatList in mobile-shell; now loaded on open; boot 580688 -> about 567345 (aim 565000 not reached)
- route test: stale after P1's first-Space change, not order dependent; now covers phone and browser
- on the merged branch only the shell, layout/routes tests, tsc, lint, format, knip, budget ran; NOT the full coverage run or the whole check-standards.sh
- check-ts-rules still reports markdown rule files that unit MD owns (rule/html, list, table rules)
- not done from 21:18: Review's "Leave a comment" heading size (not mine to start at 21:40)

## open
- 16 footer after worktree removal (app/desktop); 5 web with no project is P1's now
- fault 8 not reachable in a browser; iPhone rename fix never built (no Swift here)
- phone IDE screen open + main pane republishing alone could blank it (review, read only, low)
- the 'provider never took this prompt' seen once in a worker's own fake setup: not looked into

## round 3

| item | severity | cause | fix commit | failing test | state |
|---|---|---|---|---|---|
| 1 bundle on newest join | - | - | - | budget step | 567777 of 570000 on 24ff51f10 (under 568000, no change needed) |
| 2 "Leave a comment" heading | S3 | already scaled since 2f12560b6 | - | - | no change; 14px and 22.4px measured in headless Chrome, app not run at size 24 |
| 3 ts rules | - | - | 8a8184363 | existing space-tree | only unit MD's 6 findings in editor/markdown/rule remain; git ui clean |
| 4 blank phone IDE screen | S2 | covered pane re-claimed the editor as showing | 24ff51f10 | pane-container | fixed; proven in jsdom, not in a live browser |

On 24ff51f10: tsc, prettier, knip, budget clean; panes, layout, entities, routes tests 129 files, 1118 passed. check-standards on it: nothing of this unit's (MD rules, two app/desktop rust files, 7-file folders). NOT run on it: full coverage, lint:doctor, eslint over everything (changed files only).
21:57 note: lint:doctor had 2 warnings (filter/map chains in space-tree), fixed; on the join it lint:doctor no issues, knip clean, boot 567690 of 570000, tsc and sidebar tests (42) pass; check-ts-rules only MD markdown findings. Full coverage not run.
Waiting for COMMIT.

## gates on 18947af2cbc683404ad270e25700e70cc9b880d8 (fresh worktree)
| check | result |
|---|---|
| test:coverage | pass, 1315 files, 10714 tests; lines 95.00, branches 87.08, functions 93.92, statements 93.38 |
| tsc, eslint (0 warnings), prettier, knip, lint:doctor, build | pass |
| bundle budget | FAIL: boot 897903 of 570000 |
| check-ts-rules (panes, git ui) | pass |
| git ui: build, tsc, eslint, prettier, knip, tests | pass, 157 files, 843 tests |

Fix 22db1f36287ae0086e9a61488be362db858f437e: the draft-sending store moves to features/agent/lib/chat/draft-chat.ts. On it: boot 568206, tsc, eslint and prettier on changed, ts rules, layout+pane+chat tests 83 files 761 pass. Full suite, knip and lint:doctor NOT rerun on the fix. 568206 is above the 568000 asked for in round 3.

23:38 note: measured cause was home-actions importing draft-thread (the whole send stack); moving the draft-sending record to draft-chat takes draft-thread, draft-start and the plate editor out of boot (568166 on 4538ea39b6a5c64d0e457892e97db8a3f431e5ba, fresh build). The draft-persistence split was NOT done: a stored draft is an editor value, so even readDraft needs the serialiser; splitting means changing the stored format. draft-persistence still imports plate, so a new boot import of it would grow the bundle again (the budget step catches it). On 4538ea39b6a5c64d0e457892e97db8a3f431e5ba: build, budget, tsc, eslint (layout, agent), prettier, knip, lint:doctor pass; layout+pane+composer tests 166 files 1768 pass; fuller checks on the same change are in the section above.

## gates on aede9ee622dc4ba2e73d51eb9807e6ccdb1172dc (fresh worktree)
All pass: test:coverage (1315 files, 10715 tests; lines 95.00, branches 87.08, functions 93.92, statements 93.38), tsc, eslint 0 warnings, prettier, knip, lint:doctor, build, bundle budget (entry 15432, boot 568239 of 570000), check-ts-rules (panes, git ui), git ui build, tsc, eslint, prettier, knip, tests (157 files, 843).

## 456ff02f0a7a65da98b4d13b71d3aced939cafac
git ui: tsc, eslint, prettier, knip, tests (157 files, 843), build, ui-lock-verify pass. panes: build, budget (568164), tsc pass. (A first tsc before the build failed only for the not yet generated route tree.)
Tab row: the real SegmentedTabs and review.css in headless Chromium, light only, toolbar stood in by a box; not the whole Review page in the app. Under 420 px the count badges are hidden by the stylesheet's own rule.

## final round on bf090de7ce12d910efe88312f88ed7761e82598b (fresh worktree, nothing changed)
All pass: panes test:coverage (1315 files, 10715 tests; lines 95.00, branches 87.08, functions 93.92, statements 93.38), tsc, eslint 0 warnings, prettier, knip, lint:doctor, build, bundle budget (entry 15424, boot 568256 of 570000), check-ts-rules (panes, git ui); git ui build, tsc, eslint, prettier, knip, ui-lock-verify, tests (157 files, 843). Coverage thresholds are those of vite.config.ts.

## final round on ac743bde3379b6c5483fdfac2ba65de740941516 (fresh worktree, nothing changed)
All pass: panes test:coverage (1315 files, 10717 tests; lines 95.00, branches 87.07, functions 93.92, statements 93.38), tsc, eslint 0 warnings, prettier, knip, lint:doctor, build, bundle budget (entry 15435, boot 568212 of 570000), check-ts-rules (panes, git ui); git ui build, tsc, eslint, prettier, knip, ui-lock-verify, tests (157 files, 843).

## 01:39 note: blank document page after its thread is deleted (f12689f00df891043599306c5a6b323959eee924)
Cause (red test first, 4 failing): the page looked its workspace up in the thread's record; a page bound after the delete found none and drew nothing. A thread's workspace id is its own id (views-from-entities.ts), so no lookup is needed: the lookup and the hold of e480314272 are deleted. No Rust change.
Tests: rich view and Markdown preview bound after the thread is gone, HTML preview, a never-read file draws nothing, front-tab keep (existing). Pop-out is the same bind-anew path, no separate test. "Moved to another folder" cannot change the workspace id, no separate test. App restart with a gone thread: same as the first cases when text was read, nothing when not.
On it: tsc, eslint (entries), prettier, ts rules, entries tests (32 files, 186); knip, editor tests, comments and budget (568215) were run one small condition-naming edit earlier. Full suite not run. NOT seen in a real app.

## 02:04 note: go-macos (60789ce01b1249af5bd1a3b6e42be14aab838e89)
1. /bin/true: both uses in terminal/session_test.go now use exec.LookPath("true") (a906ca5c4); package passes -race -count=3. Other fixed paths seen: tests/flows/fault/slow/fs_test.go:184 /bin/true and :239 /proc/self/mountinfo, fake/hermes/.../attach_test.go /proc/<pid>/fd, variant/live and fault/boot /bin/sleep (exists on macOS); terminal tests /bin/cat and /bin/sleep (exist on macOS). Nothing of the kind found in extensions/git tests by path search; GNU-only flags searched for --reflink, -printf, readlink -f, stat -c, sed -i: none.
2. Library claim confirmed in two lines: interruptOnDone reads c.db unlocked (sqlite.go:765) while Close zeroes it under the lock (1423). interrupt() takes that lock and checks tls, so it cannot use a closed handle: harmless in effect, still a data race.
Cause on our side: the pool, not the quit order (the bus closer cancels and waits for readers before the stores close). Read pool and event store allow 4 open but kept Go's default 2 idle, so a connection was closed as soon as it was returned, cancelled read or not. Now idle = open (60789ce01); tests red then green; adapter tests and lint pass. Cost: up to 4 sqlite connections stay open per database.
Race runs, -race -count=200 with every core busy, both cut off by time: before 21 passes 0 races (an earlier longer run logged no count, 0 races), after 152 passes 0 races. So the fix is NOT proven by reproduction. It removes the close-on-return path; a close at database shutdown remains, after readers have ended.

## final round on b713cf4b646543ede5e38dc5755c3251369f615c (fresh worktree, nothing changed)
All pass: panes test:coverage (1315 files, 10722 tests; lines 95.00, branches 87.10, functions 93.92, statements 93.38), tsc, eslint 0 warnings, prettier, knip, lint:doctor, build, bundle budget (entry 15429, boot 568214 of 570000), check-ts-rules (panes, git ui); git ui build, tsc, eslint, prettier, knip, ui-lock-verify, tests (157 files, 843). Go and Rust were not part of this round.
