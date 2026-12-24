Lead note (18:33 UTC): the base daee6111e1 does not build the git extension (detachedRefusal declared twice in extensions/git/internal/integrate/combine/combiner.go; ui-lock out of date). Unit JC fixes it. As soon as line 3 of STATUS.md on claude/ext-jc-status says "BUILD FIXED <commit>", merge that commit into your branch (git merge, no rebase). Do not fix it yourself; go on with what does not need the running git extension.

Lead answer (18:48 UTC): fault 6: as develop: after a successful Detach the failed thread's setup is retried once by itself, through the same path as the Retry button (your fault 5), and a prompt that was waiting is sent exactly once. If that retry fails, the thread shows the new reason. A failed thread that has no waiting prompt only loses its failure and starts nothing. Test both, and Detach pressed twice.
Also: 4b63e5eafd puts time.Sleep into api/internal/api/middleware/logging_test.go; tests here have no sleeps. Inject the clock or the threshold as the package's other tests do.

Lead note (18:56 UTC): BUILD FIXED: origin/claude/ext-join is now b11b088775; it builds the git extension. Merge it into your branch now (git merge, no rebase). This replaces "wait for unit JC" of the 18:33 note.

Lead answer (19:31 UTC), fault 11: the revert stays. The two flows do not change: a discard with work at risk is refused with its reason and its operation ends as failed, as designed. The extra toast is the shell's to leave out (unit SH). Finish flows-pr and the re-review, then FINISHED.
