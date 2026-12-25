STUCK 86e3680ce6: golangci-lint red (gocyclo 17 > 15, api/tests/flows/variant/live/live.go:76, from 77da39f4fd); tests, vet, deadcode, flows 151/0, coverage 92.25 % green
2026-12-25T04:03:42Z


## Final Go round, COMMIT 7f8ce9612880e2aad59610fc08d30ccbb46c1a8b
| check | commit | passed | failed | skipped | duration |
|---|---|---|---|---|---|
| flows-pr plain | 7f8ce96128 | 151 | 0 | 5 (shell variants: no desktop shell here) | 202 s |
| flows-pr linked TMPDIR | 7f8ce96128 | 151 | 0 | 5 | 200 s |
| race tests | 7f8ce96128 | running | **4 packages: build failed** | - | - |
| race tests + coverage, shards 0+1 (interrupted run) + shard 2 rerun: **92.16 %** (61004/66194), 5 packages missing | 7f8ce96128 | all other packages | 5 packages do not build | - | - |
| go vet api and extensions/git | 86e3680ce6 | ok | 0 | - | - |
| the 5 packages, -race | 86e3680ce6 | 75 tests | 0 | 0 | - |
| merged coverage **92.25 %** (61067/66194): profiles of 7f8ce96128 + the 5 packages; the other Go code is identical (only those 5 test files differ) | 86e3680ce6 | - | - | - | - |
| flows-pr plain | 86e3680ce6 | 151 | 0 | 5 (shell variants) | 284 s |
| deadcode | 86e3680ce6 | clean | 0 | 0 | 11 s |
| golangci-lint 2.14.0 | 86e3680ce6 | - | **1 issue** | - | 37 s |

## Earlier results below

## NEW FINAL COMMIT ac743bde3379b6c5483fdfac2ba65de740941516
| check | commit | passed | failed | skipped | duration |
|---|---|---|---|---|---|
| flows-pr, 4 shards, nothing beside it | ac743bde33 | 150 | **1: UF-HST-02 api/steady** | 5 (shell variants) | 240 s |
| race + merged coverage **92.72 %** (61268/66077) | ac743bde33 | 1207 packages | 0 | 200 without tests | 1530 s |
| deadcode / golangci-lint / go vet | ac743bde33 | clean / 0 issues / ok | 0 | 0 | 7 / 14 / 3 s |

## Results on the earlier commit bf090de7ce12d910efe88312f88ed7761e82598b
| check | commit | passed | failed | skipped | duration |
|---|---|---|---|---|---|
| flows-pr, 4 shards, nothing beside it | bf090de7ce | 151 | 0 | 5 (shell variants: no desktop shell here) | 242 s |
| race-detected unit tests (3 shards) + merged coverage **92.72 %** (61262/66071 statements, floor 92 %) | bf090de7ce | 1207 packages | 0 | 200 packages without tests | 1579 s |
| deadcode | bf090de7ce | clean, 0 baselined | 0 | 0 | 7 s |
| golangci-lint 2.14.0 | bf090de7ce | 0 issues | 0 | 0 | 24 s |
| go vet | bf090de7ce | ok | 0 | 0 | 4 s |

## Results on the earlier commit d6b9d9982ab9ebbe815e7ee93501a4c76fee09fb
| stage | check | commit | passed | failed | skipped | duration |
|---|---|---|---|---|---|---|
| 2 | flows-pr run 1, 4 shards | d6b9d9982a | 151 | 0 (make rc=0) | 5 (shell variants: no desktop shell here) | 272 s |
| 2 | flows-pr run 2, 4 shards | d6b9d9982a | 151 | 0 (make rc=0) | 5 (shell variants: no desktop shell here) | 243 s |
| 2 | flows-pr run 3, 4 shards | d6b9d9982a | 151 | 0 (make rc=0) | 5 (shell variants: no desktop shell here) | 244 s |
| 2 | Race-detected unit tests (3 shards) + merged coverage **92.72 %** (61153/65951 statements, floor 92 %) | d6b9d9982a | 1207 packages | 0 | 200 packages without tests | 1641 s |
| 2 | deadcode | d6b9d9982a | clean, 0 baselined | 0 | 0 | 8 s |
| 2 | go-checks: test names, vet, build + arm64 | d6b9d9982a | 3 steps | 0 | 0 | 0 / 19 / 17 s |
| 2 | migration -race | d6b9d9982a | 261 | 0 | 1 (TestRealCopy_MaintainerStore: needs a real store copy) | 155 s |
| 2 | extension-git: verify (375 Go packages ok) | d6b9d9982a | ok | 0 | - | 798 s |
| 2 | extension-git: page (types, lint, knip, tests) | d6b9d9982a | 843 tests | 0 | 0 | 60 s |
| 2 | extension-git: extkit | d6b9d9982a | 2 subtests | **14 subtests** (same on 3 runs) | 2 (OffOn, KillWrite) | 44 s |
| 2 | go-lint (golangci-lint 2.14.0) | d6b9d9982a | 0 issues | 0 | 0 | 49 s |

## Earlier (rehearsals and findings)


| stage | check | commit | passed | failed | skipped | duration |
|---|---|---|---|---|---|---|
| 1 | flows-pr, 4 shards, run r0 (nothing beside it) | c9ed74281d | 151 | 0 | 5 (shell variants: no desktop shell here) | 455 s incl. build |
| 1 | UF-THR-04 + UF-THR-20 alone, 10 runs in a row | c9ed74281d | 20 of 20 | 0 | 0 | ~70 s per run |
| 1 | same pair, 3 loops beside a full 4-shard run (more load than CI) | c9ed74281d | see table below | see below | 0 | - |
| 1 | flows-pr run r1, with those 3 loops beside it | c9ed74281d | see logs | 2 of 4 shards | - | 427 s |
| 1 | go-checks: test names, vet, build + arm64 cross build | c9ed74281d | 3 steps | 0 | 0 | 0 / 37 / 62 s |
| 1 | go-checks: deadcode | c9ed74281d | clean, 0 baselined (second try; first failed on setup, below) | 0 | 0 | 5 s |
| 1 | go-lint (golangci-lint 2.14.0) | c9ed74281d | 0 issues | 0 | 0 | 132 s |
| 1 | migration (-race) | c9ed74281d | 260 tests | 0 | 1 (TestRealCopy_MaintainerStore: needs a real store copy) | 276 s |

Note: ext-fc-status is the only branch this session may push, so no "FC:" commit goes to claude/ext-fc. Flow fixes are reported here as proposals.

| failure | cause | fault |
|---|---|---|
| UF-THR-20: home.thread.get "working" got true, want false (1 of 11 loaded runs that booted) | The first turn publishes two identical entity events (state ready, title hello, lastTurn failed). The second wait-for matches the leftover one, so it passes before the second turn has run. api/tests/flows/scenarios/THR/UF-THR-20.yaml:35 (line 34 is the same pattern). It should wait for state running first, or match the second turn. | TEST |
| UF-THR-04 and other cases (THR-07, THR-16, THR-21, TRE-08, ...): "start engine: wait ready: context deadline exceeded" | 30 s ready limit (api/tests/flows/engine/timeouts.go:6) exceeded with 7 harnesses on 4 CPUs. Not seen without the extra loops. Why boot takes this long under load is not established. | MACHINE (load added by the repeat loops) |
| deadcode: "packages contain errors" | This machine has Go 1.27.5 installed beside GOTOOLCHAIN=go1.26.10; deadcode's version probe saw 1.27. Fixed by putting the 1.26.10 bin first on PATH. | MACHINE (fixed) |

## UF-THR-20 follow-up (answer to lead note 20:27)
- Publishers of thread.changed: api/internal/engine/agent/internal/thread/store/internal/projection/fact.go:48 (record changes) and api/internal/engine/agent/internal/service/recovery/ledger_subscriber.go:99 (busy flip). origin/develop (9b61273c) has neither, nothing to compare.
- The entity frame is rendered from the thread's CURRENT state when the fact is handled (api/internal/api/stream/internal/topic/space/source_thread.go:19-31). In the failing run the first turn had already failed by then: no "running" frame at all, two byte-identical "ready/failed" frames. Which fact produced which frame is not proven.
- Judgement: TEST fault. Both facts announce real changes; the state stream may repeat a state. The second frame does add nothing for this subscriber, so if repeats are unwanted that is a product decision for the lead.
- Waiting for state "running" first (my earlier suggestion) is NOT safe, since that frame can be skipped. Proposal (not yet verified): after the second prompt, wait on the second turn's own requestId in thread.row.list (turn_started requestId ...b00000000020 followed by turn_failed) instead of the state-only wait-for at UF-THR-20.yaml:34-35.

## 20:45
- The container restarted during the coverage rehearsal on c9ed74281d: shards 0 and 1 had finished (no FAIL lines), shard 2 did not finish, so there is NO total yet. Probable cause (not proven): Go build files in the RAM-backed TMPDIR. MACHINE.
- LEAD.md 20:41/20:58 allow pushing claude/ext-fc. This session's task allows ext-fc-status only, and a branch file does not widen that: no push. Proposed patches (THR-20, killwrite) will appear here as diffs for someone else to commit.

## kill-at-every-write (LEAD 20:58) on ext-join 726b5826b3: fixed in a throwaway copy, NOT pushed
- Reproduced: make -C api flows-killwrite fails 4 tests in tests/flows/killwrite ("40 threads requested, the shapes need 41"), 282 s. TEST fault (killwrite/boot.go:27).
- With the patch below: flows-killwrite ok (407 s), tests/migration/corpus/... ok, golangci-lint 0 issues on both packages.
- Other callers: none with a fixed small count; flows/soak/budget do not call the corpus, the rest use probe.SmallThreads/BigThreads.

```diff
diff --git a/api/tests/flows/killwrite/boot.go b/api/tests/flows/killwrite/boot.go
index 0e3504cfe6..eb600358d4 100644
--- a/api/tests/flows/killwrite/boot.go
+++ b/api/tests/flows/killwrite/boot.go
@@ -23,9 +23,8 @@ const (
 	PointBootMigration = "migrate, boot steps"
 	EnvExitAt          = "CROWBAR_TESTHOOKS_EXIT_AT"
 
-	bootCorpusSeed    = 1
-	bootCorpusThreads = 40
-	bootCommitsBound  = 512
+	bootCorpusSeed   = 1
+	bootCommitsBound = 512
 )
 
 var ErrDiverged = errors.New("killwrite: a killed boot migration ended differently from an undisturbed one")
@@ -108,7 +107,7 @@ func bootRun(
 		return world.Totals{}, bootCompleted, err
 	}
 	legacy := home.Crowbar
-	if _, err = corpus.Generate(ctx, legacy, plan.Spec{Seed: bootCorpusSeed, Threads: bootCorpusThreads}); err != nil {
+	if _, err = corpus.Generate(ctx, legacy, plan.Spec{Seed: bootCorpusSeed, Threads: corpus.MinThreads(bootCorpusSeed)}); err != nil {
 		return world.Totals{}, bootCompleted, fmt.Errorf("legacy home: %w", err)
 	}
 	spec, err := specFor(config, home)
diff --git a/api/tests/migration/corpus/populate.go b/api/tests/migration/corpus/populate.go
index 4106bee312..8a7f6b4057 100644
--- a/api/tests/migration/corpus/populate.go
+++ b/api/tests/migration/corpus/populate.go
@@ -9,13 +9,22 @@ import (
 	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/record"
 	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/scenario"
 	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/tally"
+	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
 )
 
 var ErrTooSmall = problem.New(problem.InvalidArgument, "corpus: the thread count is below the threads its fixed shapes need")
 
-func populate(
+func MinThreads(
+	seed uint64,
+) int {
+	b := draft.NewBuilder(plan.Spec{Seed: seed}, "")
+	addShapes(b)
+	return tally.Of(b.World).Threads
+}
+
+func addShapes(
 	b *draft.Builder,
-) error {
+) {
 	history.AddTerminalProfiles(b)
 	scenario.AddMainSpace(b)
 	scenario.AddDeletingSpace(b)
@@ -24,6 +33,12 @@ func populate(
 	record.AddOperations(b)
 	record.AddReviews(b)
 	record.AddSettings(b)
+}
+
+func populate(
+	b *draft.Builder,
+) error {
+	addShapes(b)
 	remaining := b.Spec.Threads - tally.Of(b.World).Threads
 	if remaining < 0 {
 		return fmt.Errorf("corpus: %d threads requested, the shapes need %d: %w",
```

## UF-THR-20 patch (lead accepted the approach), proven in a throwaway copy of ext-join 726b5826b3, NOT pushed
- 20 of 20 alone (2-4 s each), 5 of 5 beside shard 4 of 4. THR-20 only.
```diff
diff --git a/api/tests/flows/scenarios/THR/UF-THR-20.yaml b/api/tests/flows/scenarios/THR/UF-THR-20.yaml
index 05108f0ae4..810e7ec889 100644
--- a/api/tests/flows/scenarios/THR/UF-THR-20.yaml
+++ b/api/tests/flows/scenarios/THR/UF-THR-20.yaml
@@ -31,8 +31,20 @@ when:
         text: hello
         clientRequestId: 7a110000-0000-4000-8000-b00000000020
       expect: {status: 200}
-  - wait-for: {event: chat, deadline: 30s, match: {/data/id: 7a110000-0000-4000-8000-000000000020, /data/working: false, /data/title: hello}}
-    versions: {v1: {wait-for: {event: entity, scope: "space:${space.main.id}", deadline: 30s, match: {/kind: thread, /id: 7a110000-0000-4000-8000-000000000020, /data/state: ready, /data/title: hello}}}}
+  - get-until:
+      action: thread.row.list
+      args: {projectId: "${space.main.id}", chatId: 7a110000-0000-4000-8000-000000000020, before: 1000, bytes: 262144}
+      deadline: 30s
+      ordered:
+        /rows:
+          - kind: turn_started
+            body: {requestId: 7a110000-0000-4000-8000-b00000000020}
+          - kind: turn_failed
+  - get-until:
+      action: home.thread.get
+      args: {projectId: "${space.main.id}", id: 7a110000-0000-4000-8000-000000000020}
+      deadline: 30s
+      expect: {working: false}
   - get:
       action: home.thread.get
       args: {projectId: "${space.main.id}", id: 7a110000-0000-4000-8000-000000000020}
```

## Engines "not ready within 30 s": which start step (LEAD 20:27 item 2)
- Step: compiling the bundled git extension's WebAssembly at boot, before the daemon listens. Goroutine dump of a slow start: serve.go:71 > internal.go:87,124 > internal/steps.go:163 > engine/extension/lifecycle.go:443 (Boot, SeedBundled) > internal/seed/seed.go:17 > internal/bundle/packages.go:50,101,148 > runtime/engine_compile.go:34 > runtime/loader/bound.go:63 > wazero CompileModule.
- Timing on 4 CPUs: whole boot 2.1-2.6 s quiet, about 2.25 s of it between the last discovery warning and "daemon: listening". With 24 CPU burners: not listening after 10 s in 3 of 3 (dumps show the main goroutine in the wazero compiler).
- The compile cache lives under each daemon home (runtime/engine.go:44), so every fresh test home compiles again.
- Judgement: MACHINE/load for the reds seen (only with my extra loops; run r0 had none). Not shown to be slow without need in a real install, where the cache persists. Whether boot should listen before compiling is the lead's call.
- origin/develop (9b61273c) has neither thread.changed publisher, so it does not publish that entity event at all.

## LEAD 21:11
- Full rehearsal started ~21:12 on claude/ext-join 3a43f7e47d. Both patches above still apply to it.
- Item 1 (killwrite): patch above, proven on 726b5826b3. Not pushed: this session may push only ext-fc-status, so claude/ext-fc is not created here. Someone else must commit both patches.
- Item 2 (lib.sh failure summary): not done; code changes are outside this test-and-report task.
- Item 3 (failing -race test): will be answered from this run.

## Full rehearsal on ext-join 3a43f7e47d
| check | passed | failed | skipped | duration |
|---|---|---|---|---|
| flows-pr, 4 shards, nothing beside it | 151 | 0 | 5 (shell variants, no desktop shell here) | 288 s |
- 21:39: coverage restarted in CI form (whole shards); my batched variant was too slow (tests/extkit alone 532 s under -race). /dev/shm peaked at 653 MB, so the earlier guess that build files caused the container restart was WRONG; cause unknown.
| Race-detected unit tests (3 shards in sequence) + merged coverage | 1205 packages | 1 package (tests/flows/killwrite: 3 tests) | 200 packages without tests | 1712 s |

- Coverage on 3a43f7e47d: 92.60 % (60883/65745 statements), floor 92 %.
- LEAD item 3: the only failing test under -race in this run is tests/flows/killwrite (TestRunBootMigration_SurvivesAKillAtEveryStep, _FlagsAKillThatLosesAStep, _SurvivesAKillAfterTheEngineIsReady): the corpus-count fault, fixed by the killwrite patch above. TEST. No data race reported. If unit JC means another test, it did not fail here.
| go-checks: test names, vet, build + arm64, deadcode (3a43f7e47d) | all | 0 | 0 | 0/16/16/9 s |
| go-lint (3a43f7e47d) | - | 4 issues | 0 | 39 s |
| migration -race (3a43f7e47d) | 260 tests | 0 | 1 (needs a real store copy) | 160 s |

- RED go-lint on 3a43f7e47d (TEST files): internal/engine/extension/registry/internal/grant/approval_book_test.go:816:14 (contextcheck); internal/adapter/adapter_test.go:132, :152, :170 (thelper). Commit 4a32cff2b "E3: keep the new tests within the lint rules", now in ext-join, touches these paths; not re-linted yet.

## RED: extkit on d6b9d9982a (make -C extensions/git extkit; CI job extension-git): TEST data fault, fix proven
- 14 subtests (Rerun/git.* and Redeliver/*) fail while seeding: "act git git.review-post: status 400 invalid_argument: review: missing owner key".
- Cause: 5d2b9d8834 (HG2) takes the review owner from the call's folder (extensions/git/internal/review/action_handle.go:54-58); extensions/git/report/extkit-subject.json:33-45 still sends "workspace" and names no folder.
- With the patch below, in a throwaway copy: extkit passes, 17 PASS lines, 0 FAIL, the same 2 skips. Not pushed (this session does not push claude/ext-fc).
```diff
diff --git a/extensions/git/report/extkit-subject.json b/extensions/git/report/extkit-subject.json
index 7853c857b9..46e7e4c169 100644
--- a/extensions/git/report/extkit-subject.json
+++ b/extensions/git/report/extkit-subject.json
@@ -33,8 +33,8 @@
     {
       "id": "git.review-post",
       "origin": "user",
+      "folderId": "{folder.id}",
       "values": {
-        "workspace": "{folder.thread}",
         "filePath": "README.md",
         "lineNumber": 1,
         "side": "right",
@@ -55,7 +55,6 @@
       "strategy": "squash"
     },
     "git.review-post": {
-      "workspace": "extkit-branch",
       "filePath": "README.md",
       "lineNumber": 1,
       "side": "right",
@@ -65,6 +64,10 @@
     }
   },
   "Calls": {
+    "git.review-post": {
+      "id": "git.review-post",
+      "folderId": "{folder.id}"
+    },
     "git.lock": {
       "id": "git.lock",
       "folderId": "{footer.folder}"
```

## Rehearsal on 1c704fd291 (LEAD 23:31)
| check | passed | failed | skipped | duration |
|---|---|---|---|---|
| flows-pr, 1 round, 4 shards | 151 | 0 | 5 (shell variants) | 251 s |
| extkit | all | 0 | 2 (OffOn, KillWrite) | 238 s |

## UF-GIT-03 race on 0a0827b700 (LEAD 23:42): caught, PRODUCT fault
- Counts: api/steady case, 6 streams at once + 4 CPU burners: 271 runs, 7 red. All 7 have the move error in engine.log ("apply move of ...0909: thread: move target is still being prepared"). In the test output it shows as "settle steady: when step 18: wait for entity: ... did not arrive before the deadline".
- Order in the log: FCFAIL (approval) -> retry: FCRETRY -> 2-18 ms later a second FCFAIL with the FIRST attempt's reason ("Git needs approval") -> ApplyMove refuses.
- Who: the lead's suspect is right. Stack of the second Fail:
  engine/bus/subscription.go:255 -> app/flow/reconcile/internal/tracking/follower.go:87 -> tracking/lapse.go:13 (applyStop) -> reconcile/internal/expiry/expirer.go:79 (Expire) -> expirer.go:138 (settle) -> expirer.go:202 (failThread) -> engine/agent/internal/service/edit/writing.go:67 -> thread/failer/failing.go.
- So the stop of attempt 1 is applied to the thread after retry has revived it for attempt 2. That Expire reads operation then tree across the retry is the lead's reading; the stack proves the caller, not the exact interleaving.
- Fix direction (lead's step 2, not done here): fail/settle only against the operation Version/Attempt the decision was read at.
- Second Retry by a person: NOT tested. From retrying.go a failed thread may be retried again; whether it then succeeds is unproven.
- Logging was temporary, in a throwaway copy; nothing changed in the repository.

## UF-GIT-03 on d594068fa3 (LEAD 23:54)
- Q2, answered: the stopped operation is the SAME one the retry reopens. op.ID = the thread id (7a12...0909), kind thread.create; BeginAttempt returns 7a12...0909/attempt-2. Seen SETTLE lines: state=lapsed attempt=1 version=2, waits=false, busy=0. Git's own git.worktree-add has another id and was never settled. So the gate applies to this case.
- 00:00 UTC: 102 runs (6 streams + 4 burners), 0 red; on the old commit 7 of 271 were red. After-retry failing of ...0909 by the expirer: none seen.

## 00:07 UTC, d594068fa3: first red (PRODUCT, cause of the failed state NOT yet known)
- 314 finished runs, 1 red (step 18 wait). Old commit: 7 of 271 with "move target is still being prepared"; that message did not occur here.
- engine.log: "newthread: retry ...0909: record git.new-thread of git: repository/operation: operation 7a12...0909: cannot progress while failed: conflict".
- Trace (times 00:04:46): .5466 first attempt FAIL (approval); .5498 SETTLE attempt=1 lapsed; .5537 BEGIN gives attempt-2; .5538 RETRY; .6232 git.worktree-add running; .6256 EXPIRE/SETTLE thread.create state=FAILED attempt=2 version=4 waits=false busy=0; .7199 thread FAIL with the "cannot progress" reason.
- The expirer only observed that state (it did not fail the thread). WHO wrote failed into attempt 2 between .5537 and .6256 is not logged: next experiment should log every operation transition to failed with op.Error and the stack.

## 00:20 UTC, d594068fa3 with logging of operations.Fail (finish.Fail)
- 400 more runs (262 + 138), 0 red. Total on d594068fa3: 714 runs, 1 red (the one above, before this logging).
- Attempt 1's late failure really is by id only. Stack: newthread/internal/provisioning/provision.go:35 -> newthread/internal/failure/fail.go:42 -> repository/operation/internal/command/operations.go:95 -> finish/fail.go. It runs after the thread was failed.
- In green runs it returns "stale: conflict" because the operation is already lapsed (144 seen on ...0909; 1 of them logged after BeginAttempt, also refused). If it lands after BeginAttempt it would fail attempt 2, which matches the red. That successful write was NOT observed: supported, not proven.

- Who-writes (LEAD 00:15): no, the logging had NOT caught the writer in a red run; it was added after the one red, and saw the late Fail only in green runs.

## 00:37 UTC, fix verification on 2c5b36fee9f86130dfabbfa0963de0191fd52cce
- UF-GIT-03 api/steady, 6 streams + 4 burners: **504 runs, 0 red** (150 at 00:28, 0 red). Throwaway copy with temporary logging only.
- Before the fix: 0a0827b700 7 red of 271; d594068fa3 1 red of 714.

## UF-HST-02 api/steady red on ac743bde33 (flows-pr run)
- "start engine: engine: exited before it was ready / exit status 1". Run alone 3 times: passes (4-5 s). Not counted green.
- The engine's output was not kept (boot failed, no artifacts), so the cause is NOT proven.
- Most likely, TEST harness: the case needs a TLS device listener; the harness picks the port by binding 127.0.0.1:0 and closing it (api/tests/flows/engine/sandbox/free_port.go:21, used at variant/live/hosts.go:202), and the engine binds it on 0.0.0.0 later, so another of the 4 shards can take it. Checked: with that port held, `crowbar serve --host tcp://0.0.0.0:<port>` exits 1 ("That port is already in use").
- To prove it on a next occurrence the harness would have to keep the engine log when boot fails.

## Linked TMPDIR (LEAD 01:41 A), ext-join 5c80d5136a, 01:53
- flows-pr, TMPDIR = symlink to a real directory: 110 passed, **41 failed**, 5 skipped.
- 40 are "Not inside this Space" (403): UF-TRE-02, UF-TRE-09, UF-TRE-14, UF-TOL-04, UF-TOL-06, UF-GIT-02, UF-GIT-14, UF-GIT-21, UF-GIT-23, UF-REV-01, UF-REV-03, UF-SPC-04, UF-TRE-04, UF-TRE-10, UF-GIT-10, UF-GIT-19, UF-REV-05, UF-REV-07, UF-TRE-01, UF-TRE-03, UF-TRE-08, UF-TRE-15, UF-GIT-03, UF-GIT-15, UF-GIT-17, UF-GIT-20, UF-GIT-22, UF-REV-02, UF-WRK-18, UF-WIN-03, UF-TRE-07, UF-TRE-11, UF-TRE-13, UF-TOL-03, UF-GIT-05, UF-GIT-13, UF-GIT-18, UF-GIT-24, UF-REV-04, UF-REV-06.
- 1 other: UF-PRV-12 api/steady (step 19 wait for "entity" never came); checking it alone.
- UF-PRV-12 alone: linked TMPDIR 1 red of 3, then 1 of 10; plain TMPDIR 0 of 13. Same message (step 19). Small sample, cause not established: flaky, possibly path related.

## Engine start time split (LEAD 01:41 B), 01:56, Linux, taskset 3 CPUs (throwaway copy with timers)
| condition | whole boot | of which unpack + compile + install of the bundled git extension |
|---|---|---|
| one engine, quiet | 1.73 s | 1.60 s (93 %) |
| 4 engines at once + 3 busy loops | 3.6 - 5.0 s | 3.3 - 4.8 s |
- Deadline: 30 s (api/tests/flows/engine/timeouts.go:6). Not reached here; earlier on 4 CPUs only with ~7 harnesses. The macOS runner itself is not measured.
- Kept between engines of one run? NO: the compile cache is under each daemon home (internal/engine/extension/runtime/engine.go:44), and every flow has a fresh home.
- Proposal (not written): the harness gives all engines of one run one shared wazero cache dir (a testhooks-only setting), so the extension is compiled once per run; the 30 s stays.

## Lasting check for linked paths, proposal (two lines, not written)
One scenario given-item that reaches the Space's repo through a symlink, on three existing cases: UF-GIT-02, UF-TRE-01, UF-REV-01 (git, tree and review guards).
No new cases, no second pass of the suite. This session does not push; another unit would write it.

## UF-PRV-12 (LEAD 01:57), ext-join 5c80d5136a, 02:05: FLOW fault (timing), not the linked path
- Side by side under 4 busy loops: linked TMPDIR 2 red of 40, plain 6 of 40.
- All 8 reds: step 19 waits for operation ...0112 version 11 (scenarios/PRV/UF-PRV-12.yaml:75), which is never sent; the stream goes to version 14 (attempt 5).
- Why: the flow posts retry-provision twice back to back (the two posts just above) and expects ONE new attempt. The second is a no-op only while the first runs (app/flow/newthread/internal/retrial/retry.go); "command not found" fails in milliseconds, so the second often starts attempt 5. The frame is rendered from the operation's current state (api/stream/internal/topic/operation/deltas.go:36), so failed version 11 is then skipped.
- Product behaves as written (a retry of a failed operation starts an attempt). Fix is in the flow: it cannot hold an attempt open with a missing CLI, so drop the second back-to-back retry here (move "double Retry is one attempt" to a case whose attempt can be held), or assert only the end state. No longer deadline.

## NG half 1 (LEAD 01:58), ext-join 85d9638327, 02:14
| run | passed | failed | skipped |
|---|---|---|---|
| flows-pr, linked TMPDIR | 150 | 1: UF-TRE-07 api/steady | 5 |
| flows-pr, plain TMPDIR | 150 | 1: UF-PRV-12 api/steady (the flow timing fault above) | 5 |
- All 40 "Not inside this Space" cases are green.
- UF-TRE-07 linked: "then check 1: file .../fake-claude-launches/<session>: content lacks \"cwd: /dev/shm/fc/ln/TestFlows..." (checking whether this is half 2).
- UF-TRE-07 linked: 3 of 3 alone, deterministic. The agent's cwd is recorded RESOLVED (.../real/.../git/feature-target.1, PWD too; same for the repo cwd), while scenarios/TRE/UF-TRE-07.yaml expects ${workdir}, spelled through the link. The first half resolves linked project and repository paths (42f38c64c5), so this looks like a FLOW/harness expectation (resolve ${workdir} once in the harness), not a 403-type fault; if agents should keep the linked spelling it is NG's half 2. Lead's call.
- UF-PRV-12 answer (due 02:20): see the section above, flow timing, not the link.

## Complete linked fix (LEAD 02:07/02:20), tested on ext-join 45752c2e34 (newest at 02:20, contains cc7bf9e595), 02:28
| run | passed | failed | skipped | engine starts: median / longest |
|---|---|---|---|---|
| flows-pr, linked TMPDIR | 150 | 1: UF-TRE-07 api/steady | 5 | 1.80 s / 3.73 s |
| flows-pr, plain TMPDIR | 151 | 0 | 5 | 1.68 s / 3.21 s |
- UF-TRE-07 message: "then check 1: file .../fake-claude-launches/<session>: content lacks cwd: /dev/shm/fc/ln/..." (scenarios/TRE/UF-TRE-07.yaml:198). Cause as above: the agent gets the RESOLVED folder path, the flow expects the linked spelling.
- 40 "Not inside this Space" cases: all green.
- Total time: linked 208 s, plain 200 s (ac743bde33 was 240 s), with the shared compile cache.
- go test -race on the packages with Go changes since ac743bde33: api 20 packages ok, 0 failed; extensions/git 15 packages, 12 ok + 3 without tests, 0 failed; 27 s. No data race.

## NG worktree-removal head (LEAD 02:29), ext-join 29d8a6770f (contains df9f7e1abe)
| run | passed | failed | skipped | duration |
|---|---|---|---|---|
| flows-pr plain | 151 | 0 | 5 | 201 s |
| flows-pr linked TMPDIR | 150 | 1: UF-TRE-07 (same message) | 5 | 203 s |
| extkit | all | 0 | 2 (OffOn, KillWrite) | 240 s |

### Disk after removal (02:43, kept workdirs, throwaway copy)
- NO flow looks at the disk after a worktree removal. UF-GIT-17 refuses the discard (403), UF-TRE-02 removes a repo without thread worktrees. UF-GIT-17 is the one to extend (git.discard-done with consent discard-work-at-risk, then assert the directory and `git worktree list`).
- By hand, that step added: discard answered 200; the worktree directory spaces/<id>/git/feature-risk.1 is gone and `git worktree list` shows only the main one. Branch feature/risk still exists.
- Kept workdirs of UF-GIT-17/21/15/03, TRE-02, THR-13 (no removal step): nothing listed is missing on disk, nothing under spaces/*/git is unlisted.
- NOT checked: Delete Repo with live thread worktrees, undo-expired delete, failed create cleanup.

## RED on 7f8ce96128 (03:38): 4 test packages do not build (TEST code)
- internal/api/route/resource/space/space_test.go:275: *world does not implement creation.Roots (missing method Resolve)
- internal/api/route/resource/space/internal/editing/editing_test.go:201: same
- internal/api/route/resource/space/internal/icon/icon_test.go:276: same
- internal/app/flowset/flows_test.go:122: osFiles does not implement dependency.Files (missing method Resolve)
- The interfaces gained Resolve (linked-folder fix); these four test doubles did not. Fix: add the method to each. flows-pr (151/0 plain and linked) does not compile them.

## RED lint on 86e3680ce6 (same code on 7f8ce96128): CI job go-lint
- api/tests/flows/variant/live/live.go:76: cyclomatic complexity 17 of func (Live).assemble is high (> 15) (gocyclo). Last change there: 77da39f4fd "JC: flows compile the bundled extension once per run ...". TEST harness code; fix by splitting the function, not by loosening lint.
