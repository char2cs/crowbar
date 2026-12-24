Lead note (19:53 UTC). In the rehearsal run `make -C api flows-pr` FIRST, before coverage and the Go jobs. UF-THR-04 and UF-THR-20 have failed in earlier runs and nobody knows why yet: if they fail, find the cause (keep the artifacts, run each alone, then beside its shard neighbours); if they pass, run both ten times in a row, and also while the other shards run. For each say whether product, test or machine is at fault, with file and line. Product faults: push the finding at once, line 1 "QUESTION". Rehearse on origin/claude/ext-join 46443f8725 if you have not built yet; else keep c9ed74281d (same Go code).
The build waits for a few late fixes: the final commit now comes at about 20:30 UTC.

Lead note (20:25 UTC): the owner: "do not leave stuff out of tonight's build, bake everything in". So the freeze waits for ALL open items; my earlier times and "not for tonight" are void. Aim: everything pushed by 21:45 UTC, each fix as soon as its own tests pass, quality and rules unchanged. Stay awake until 01:00 UTC.
COMMIT <hash> now comes at about 22:00 UTC. Until then: your rehearsal (stage 1), then the same once more on the newest origin/claude/ext-join at 21:15 UTC, coverage included, and report every red at once.

Lead note (20:27 UTC): good find on UF-THR-20. Go on with it:
1. Why does the first turn publish two identical entity events? Name the two places that publish (file and line) and compare with origin/develop. If the second one says nothing new it is a product fault: QUESTION with the smallest fix. If both are right, fix the flow: it must wait for the change that belongs to ITS turn (a value only the second turn has, or a cursor taken before the prompt), no longer deadline, no sleep, no retry. Commit on claude/ext-fc ("FC: ..."), then 20 runs alone and 5 under load.
2. UF-THR-04 and the others that did not start within 30 s: do not raise the limit. Take one such engine log and say which start step used the time (timestamps); GitHub's runner has 4 CPUs too, so this can be the same red there. If one step is slow without need, QUESTION.
3. Stop your extra loops before the flows-pr runs that count: those run with nothing beside them.

Lead note (20:41 UTC), answer: you may push claude/ext-fc too (only that branch and claude/ext-fc-status), for the flow fix and nothing in product code. Your proposal is right: wait on the second turn's own requestId, no longer deadline. Prove it with 20 runs alone and 5 beside its shard; one commit "FC: ...", ending with "Co-Authored-By: Claude <noreply@anthropic.com>".
Still wanted from my 20:27 note: which two places publish the identical entity event in the first turn (file and line), does origin/develop publish it twice too, and which start step used the 30 s in the engines that were not ready. Put both in STATUS.md.
Base for everything from now on: the newest origin/claude/ext-join. No waiting for anybody: at 21:15 UTC the whole of your list runs once on it.

Lead note (20:58 UTC), one more for claude/ext-fc (test code only), first: GitHub's job kill-at-every-write fails in api/tests/flows/killwrite: "corpus: 40 threads requested, the shapes need 41" (run_test.go:38, boot_test.go:15,20,25; the corpus got one more shape in bebf9018f9). Take the number from the corpus' own minimum instead of a second fixed number, run the package once, push. Base: the newest origin/claude/ext-join. Look also for other callers of the corpus with a fixed count (soak, budget, flows): the same fault may wait there.

Lead note (21:11 UTC, real clock): claude/ext-join is 3a43f7e47d now and also the PR's head. For your rehearsal take that or newer.
1. killwrite's thread count from the corpus minimum: still wanted, first (GitHub fails on it).
2. api/tests/flows/run/lib.sh: when a run fails it must print, before "flows: FAILED", which flows failed with step and reason (from the shard logs, at most about 60 lines), so a failure on a GitHub runner is readable. No upload step, no change of the workflow.
3. go test -race: is there one failing test left (unit JC says so)? If it is yours, say which.
Test code goes to claude/ext-fc: push it, that branch does not exist yet.

Lead note (22:06 UTC): the freeze is planned for about 22:28 UTC. Push what is finished on claude/ext-fc NOW, in small commits, base newest claude/ext-join (fb6b498833): the kill-at-every-write thread count (GitHub still fails on it at 04f6d9978e: it needs 41, bootCorpusThreads is 40), lib.sh printing the failing case, THR-20. Do not wait for the coverage run: let it go on and report its number when it is there. Coverage on this old commit may stop as soon as "COMMIT <hash>" arrives; then flows-pr three times first, coverage second, the other Go jobs beside it as the machine allows.

Lead note (22:07 UTC), ANSWER: your killwrite and THR-20 patches are being committed on the lead's side now, and lib.sh too; you push nothing. Excellent work, coverage 92.60 % noted. Take the QUESTION out of line 1, prepare a fresh checkout and wait in the foreground for "COMMIT <hash>" (about 22:28 UTC): then flows-pr three times first, coverage second.

Lead note (22:22 UTC):
COMMIT d6b9d9982ab9ebbe815e7ee93501a4c76fee09fb (engine freeze: the Go code is final unless a review finds a blocker; desktop and panes still change). On a fresh checkout of exactly this commit: flows-pr three times in a row first (nothing beside it), then race tests with merged coverage (floor 92 %), deadcode, go-checks, migration with -race. go-lint last: its four findings in test files are being fixed separately. Report each result in STATUS.md the moment it is there, commit hash beside it; the first failure at once in line 1 with case and message.

Lead note (23:11 UTC): 92.72 % and 3 of 3, excellent. Heads-up: a small engine fix is coming (start step of a new thread at the top level of a Space, internal/app/flow/newthread), so the final commit will differ from d6b9d9982a in that package. Finish the Go jobs you are in, report them, then wait for "COMMIT <hash>". On it you run: race + merged coverage again and flows-pr once, then two more flows-pr in the background; the other Go jobs only if api changed in ways they look at (deadcode, golangci-lint: yes). Keep caches and disk ready. Read the last note of LEAD.md before each wait.

Lead note (23:15 UTC): the final commit moves to about 23:45 UTC (terminals are not restored at engine start, P1 fixes it). Go on with what you have. Your wait in the foreground now runs until 04:00 UTC, not 01:00; read the last note of LEAD.md before each wait.
