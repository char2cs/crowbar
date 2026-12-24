Lead note (18:33 UTC): the base daee6111e1 does not build the git extension (detachedRefusal declared twice in extensions/git/internal/integrate/combine/combiner.go; ui-lock out of date). Unit JC fixes it. As soon as line 3 of STATUS.md on claude/ext-jc-status says "BUILD FIXED <commit>", merge that commit into your branch (git merge, no rebase). Do not fix it yourself; go on with what does not need the running git extension.

Lead answer (18:48 UTC): fault 6: as develop: after a successful Detach the failed thread's setup is retried once by itself, through the same path as the Retry button (your fault 5), and a prompt that was waiting is sent exactly once. If that retry fails, the thread shows the new reason. A failed thread that has no waiting prompt only loses its failure and starts nothing. Test both, and Detach pressed twice.
Also: 4b63e5eafd puts time.Sleep into api/internal/api/middleware/logging_test.go; tests here have no sleeps. Inject the clock or the threshold as the package's other tests do.

Lead note (18:56 UTC): BUILD FIXED: origin/claude/ext-join is now b11b088775; it builds the git extension. Merge it into your branch now (git merge, no rebase). This replaces "wait for unit JC" of the 18:33 note.

Lead answer (19:31 UTC), fault 11: the revert stays. The two flows do not change: a discard with work at risk is refused with its reason and its operation ends as failed, as designed. The extra toast is the shell's to leave out (unit SH). Finish flows-pr and the re-review, then FINISHED.

Lead note (19:35 UTC): the time plan is shorter. Push every fix that is done and green now. New faults you find from here on: only fix one that loses a user's work or breaks a daily action, list the rest. FINISHED by 19:55 UTC with an honest table: what is not done stays out whole and is listed as open. The rules and the tests do not get weaker for this. KEEP YOUR MACHINE AND ITS BUILD after FINISHED: do not end; wait with a background loop that fetches LEAD.md every 60 seconds until 22:00 UTC, because the final checks on the joined commit will be shared out over the warm machines.

Lead note (19:42 UTC): good work; next round, the machine stays yours. Merge origin/claude/ext-join (c9ed74281d) into claude/ext-en, then fix, failing test first, one commit each, push at once, smallest and safest first:
(a) a failed move to the Space's top level shows no Retry (panes move-marker.tsx).
(b) the engine and the web accept a thread moved into a branch that is not checked out; the desktop refuses it: the engine is the owner of that rule, one refusal for all.
(c) a locked password store makes removing an extension together with its data fail: the user must be able to remove it, and must be told in plain words what could not be erased.
(d) your fault 6 rest: a deleted thread with sub-threads can keep its failed folder row; no retry by itself when the second failed folder is removed. Prove Detach, Retry and the chat's own Retry against the real git extension this time.
(e) apiserve/prepare failures that still show the internal chain.
(f) a live agent whose folder was removed gets no word: do what develop does.
(g) desktop answers over 256 KiB (git.diff) are dropped: find who owns the limit and make the answer arrive or be refused plainly.
(h) a symbolic link to a folder shows as a file in the file tree (an earlier fix was reverted: find why in the log): do what develop shows; never follow a link outside the Space for writing.
(i) your 9c, tool output of deleted threads stays on disk: first compare with origin/develop and write the smallest design (one owner that knows who uses a blob) as a QUESTION; do not build it yet.
(j) a power cut in the middle of the upgrade: the case FX-1 left open; again design as a QUESTION if it needs more than a small fix.
STATUS.md: line 1 WORKING again, a new table "round 3". Aim: a to e by 21:00 UTC. The rules are unchanged.
