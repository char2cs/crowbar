Lead note (18:33 UTC): the base daee6111e1 does not build the git extension (detachedRefusal declared twice in extensions/git/internal/integrate/combine/combiner.go; ui-lock out of date). Unit JC fixes it. As soon as line 3 of STATUS.md on claude/ext-jc-status says "BUILD FIXED <commit>", merge that commit into your branch (git merge, no rebase). Do not fix it yourself; go on with what does not need the running git extension.

Lead note (18:40 UTC): from GitHub's check `tools/scripts/check-standards.sh --changed origin/develop` (rule 17, the app knows no git names). Take these before the hunt, one commit:
(1) components/sidebar/row/sidebar-row.tsx and features/tabs/components/chip/action-chip.tsx each hold the same table from icon name to phosphor icon (and look for a third, e.g. the choice list in the new-thread footer). Make one owner of that table and let all use it. The allowlist tools/rabbyte/nogit-allowlist.txt has two entries for features/tabs/components/action-chip.tsx, a path that no longer exists: point those two at the new owner. The list must not get longer than it is now.
(2) useThreadBranch in features/window/lib/thread-branch.ts (used in use-native-files.ts and its test): a name without git words, file name included.
(3) `dropBranch` in extension-dialog.test.tsx:120,133 is only a fixture value: use a neutral key.
Then run the whole script; findings under app/desktop/crates/gradient and themepicker are not yours. Report what else it finds under app/panes.

Lead note (18:56 UTC): BUILD FIXED: origin/claude/ext-join is now b11b088775; it builds the git extension. Merge it into your branch now (git merge, no rebase). This replaces "wait for unit JC" of the 18:33 note.

Lead note (19:14 UTC): two more S3 for your list, after the numbered faults: (15) the document composer of a blank chat says "Send — Enter" in its tooltip (agent-empty-document.tsx:101) although Enter adds a line there: show the chord that sends, as the draft composer does. (16) after a worktree is removed, the new-thread draft for it shows "Git didn't answer - Retry" in the footer: find why; if the draft's place is gone it should say so in plain words or move to the place that is left, as develop does. If the cause is in the engine or extensions/git, report it. Your FINISHED time stays 19:50 UTC.

Lead note: origin/claude/ext-join is now 13dd76755f: the pane-sdk package has new, system-independent bytes and extensions/git/ui/bun.lock pins them. Merge it at your next step change, then delete .artifacts/pane-sdk/1.0.0 before you build (an old copy is reused by version and fails ui-lock-verify). If you changed app/panes/src/sdk, run `make -C app pane-sdk` and `make -C extensions/git ui-lock` after the merge and commit the lock.

Lead note (19:35 UTC): the time plan is shorter. Push every fix that is done and green now. New faults you find from here on: only fix one that loses a user's work or breaks a daily action, list the rest. FINISHED by 19:55 UTC with an honest table: what is not done stays out whole and is listed as open. The rules and the tests do not get weaker for this. KEEP YOUR MACHINE AND ITS BUILD after FINISHED: do not end; wait with a background loop that fetches LEAD.md every 60 seconds until 22:00 UTC, because the final checks on the joined commit will be shared out over the warm machines.

Lead note (19:43 UTC): "keep your machine" means: do NOT end your turn after FINISHED, or the machine falls asleep and cannot be woken (that happened to two units). Wait in the FOREGROUND with commands of up to 9 minutes that fetch your -lead branch every 30 seconds and return when it changes, until 22:30 UTC. The final commit comes at about 20:20 UTC as "COMMIT <hash>" with your share of the checks.

Lead note (19:46 UTC): very good. 5d9e0263d is in claude/ext-join. Round 2 on claude/ext-wb (merge origin/claude/ext-join first; line 1 back to WORKING; a new table "round 2"; one commit per fix, push at once; it goes in after tonight's freeze):
1. Two html marks on one text (highlight + underline, kbd + code) keep only the outer one.
2. A file name wider than the whole breadcrumb clips without an ellipsis; see it in a browser.
3. Drafts of answers to questions that were settled elsewhere stay in local storage: their owner removes them when the question settles.
4. Chat titles start with "# ": find the owner (engine or panes) and compare with origin/develop; fix it where the title is made.
5. The web app in a browser with no project shows only the splash: compare with origin/develop; if develop does the same, only report it.
6. iPhone: the prompt to rename capitalises by itself (UI-2): branch and file names must not be capitalised (app/mobile, or the field's attributes in app/panes).
7. Your faults 8 and 9 (slash catalog on a new thread, breadcrumb): see both in a browser.
8. Then hunt in what nobody has used yet: file editor and markdown preview, tablet size, the phone routes in a phone-sized browser, the settings pages the web app draws. Real clicks and keys, screenshots you look at, light and dark. Fix what you find by the same rules, test first.
FINISHED by 21:45 UTC; between rounds stay awake as told at 19:43. If "COMMIT <hash>" comes in LEAD.md, stop at a clean point and run on that commit: all panes checks of ci.yml (frontend-checks, web-tests, web-coverage, website-checks, lint:doctor), then go on.

Lead note (19:53 UTC), first thing now, before the rest of round 2, because the final checks need it: run `bun run test:coverage` in app/panes on origin/claude/ext-join 46443f8725 with nothing beside it. Unit JC saw 6 failures in a run on an overloaded machine, and once agent-chat-pane "clears the reviving signpost". Then run that test file 20 times, and once with the CPU busy (as many busy loops as cores). A test that fails only under load still has a cause (a wait on time instead of on a condition, or a real race in the product): find it and fix it, no longer timeouts. Report counts, failures and causes.

Lead note (20:19 UTC): change of plan by the owner: every finished fix goes into TONIGHT's build. Push each fix as soon as its own tests pass; what is on your branch at 20:27 UTC goes in. Nothing half done on the branch at that moment. Then stay awake for "COMMIT <hash>".

Lead note (20:18 UTC), URGENT, before anything else, due 20:27 UTC: d68cfff61f deletes text. closeMark in features/editor/markdown/rule/markdown-mark-rules.ts matches the opening tag by any sibling's value, inline code and plain text included.
"Use `<kbd>` then press </kbd> now" is saved as "Use  <kbd>then press</kbd>  now"; "`<sub>` x </sub>" loses the code; "<u>&lt;u&gt;</u>" is saved as "<u>".
Fix: only siblings of type html count: before.map((s) => (s.type === 'html' ? s.value : undefined)).lastIndexOf(`<${tag}>`). Those three cases as tests first, red, then green; push at once. If it is not pushed by 20:27 I take d68cfff61f out of tonight's build.
After that, not for tonight: "<mark>![i](u)</mark>" loses its tags on save, and text nobody edited is rewritten ("a<u>**b**</u>c" becomes "&#x61;**<u>b</u>**&#x63;"). What was not edited must come back as it was.

Lead note (20:25 UTC): the owner: "do not leave stuff out of tonight's build, bake everything in". So the freeze waits for ALL open items; my earlier times and "not for tonight" are void. Aim: everything pushed by 21:45 UTC, each fix as soon as its own tests pass, quality and rules unchanged. Stay awake until 01:00 UTC.
Order: text loss in d68cfff61f first (note 20:18); then unedited html text rewritten on save and <mark> around a picture; then the load failures of the coverage run. The no-Space splash, the browser and phone hunt, phone settings and font sizes go to the new unit P1: leave them.

Lead note (20:46 UTC). First the text loss in d68cfff61f (20:18 note): it holds up tonight's build, stop the coverage run for it. GitHub's rule check (tools/scripts/check-standards.sh --changed origin/develop) finds rule violations in today's fixes. Yours are below: fix them all, behaviour unchanged, no change to the checker or a baseline. The cure is a better name, a named boolean, an extracted function, a real test through the public API beside the file (not a hollow one). From now on run that script before EVERY push and look at the lines for your own files. A folder with 7 source files is accepted: ignore that line, never go to 8.

api/internal/engine/agent/internal/transcript/commit/ingest_title.go:10  rule 24  package-level var headingMark is mutable state; only errors.New, fmt.Errorf and problem.New sentinels, or Err re-exports of another package's sentinel, are allowed

Lead note (20:48 UTC): the text loss in d68cfff61f (code that names an html tag) is now being fixed by somebody else from the join: do NOT do it. Your next work, at once, before any coverage run: headingMark in ingest_title.go (rule 24), then unedited html text rewritten on save and <mark> around a picture. Update line 1 now: it says 19:53 since 20:12.

Lead note (21:18 UTC), FIRST: GitHub's frontend-checks fail on 3a43f7e47d: "boot bundle 580613B gzip > budget 570000B" (app/panes/scripts/check-bundle-budget.mjs; the entry itself is fine). It passed on 7451aee080. Find which modules came into the boot path since then (suspects: P1's chat list and first-Space panel in a plain browser, the markdown rules, the phone settings) by comparing the chunk lists of both builds, and load what is not needed at start by a dynamic import where the app already does so for its neighbours. The budget is NOT raised. No flash of an empty area at start, no new spinner. Aim well below: about 565000. Merge claude/ext-join first; push by 21:45 UTC; line 1 says what grew.
Then: Review's "Leave a comment" heading does not grow with the UI font size (seen on the Mac at 24). Unit MD now owns app/panes/src/features/editor/markdown/rule.

Lead note (21:22 UTC), after the bundle size: GitHub web-tests (3) on 3a43f7e47d, 1 of 3459 fails: src/__tests__/routes/_shell/index.test.ts "_shell/index beforeLoad sends an install with no host to the add-host screen": TypeError: Cannot read properties of null (reading 'options'). Find the cause (order dependent? P1's first-Space change in the same route?) and fix it at its owner.

Lead note (21:44 UTC): e31cac4946 is joined, very good. More for you, base claude/ext-join 06f33dd5bd, line 1 "WORKING round 3":
1. Bundle on the newest join: GitHub measured 584179 on 3037a95ae9, without your change (P1's d02f73b851 lets the chat list open Settings and start a thread). Measure now; if it is above 568000 load what is not needed at start later, as you did with the list. Report the number.
2. Review's "Leave a comment" heading does not grow with the UI font size (seen on the Mac at 24). Check the neighbouring headings in Review and the git extension's UI too.
3. tools/scripts/check-ts-rules.sh over app/panes/src and extensions/git/ui/src: clear every finding, also those of others (mobile-shell.tsx function length, components/layout/draft), except features/editor/markdown/rule (unit MD does those).
4. "Possible blank phone IDE screen" from your review: reproduce it at phone size; fix it if real, else say why not.
Due 22:05 UTC, small pushes. Then the COMMIT note.

Lead note (21:57 UTC), FIRST: GitHub's frontend-checks on 04f6d9978e: the bundle budget passes now (well done), but "bun run lint:doctor" fails with 2 Performance warnings; its output names no files. Run "bunx react-doctor . --verbose" in app/panes on the newest claude/ext-join (it already has 24ff51f107), fix both at the cause (no suppression), and run bun run lint:doctor, knip and the bundle size again on that join. Then the rest of round 3 (Review heading size, rule findings).

Lead note (22:18 UTC): 1af0606e69 is joined, thank you. A check before the freeze, on claude/ext-join a92fb053ff, at once: whole panes and git UI: tsc, eslint over everything with zero warnings, prettier, knip, lint:doctor, tools/scripts/check-ts-rules.sh, bundle size, then the full test run WITHOUT coverage. The newest markdown rule (919916401f, unit MD) was not type checked by its author: look there first. Fix what is clearly yours or small, push it, and report the rest in line 1 with file and message. Coverage comes on "COMMIT <hash>" (about 22:35 UTC).
