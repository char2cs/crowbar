Lead note (19:52 UTC), one more fault, after (e): (k) saved answers for repeated requests (the idempotency store, adapter/store/idempotency) are never removed: Expire has no production caller, so they stay on disk until the same key comes again. Find the owner that already runs expiry on a clock (app/repository/operation/internal/command/timer, flow/reconcile/internal/tracking/lapse) and let it expire these too; no new timer. Also say in STATUS.md how many bytes on disk a created and deleted thread leaves for good, which tables hold them, and whether origin/develop keeps the same.

Lead note (20:00 UTC), on (c), 143cb7d45. The principle is right (remove it, say what stays). Correct it now, before the next fault; unit AF needs it for UF-EXT-05 (it removes the extension "workflow" while the keyring will not open, and must succeed):
1. An extension that could never save a secret is removed without touching the keyring and without a message. Find the owner of that fact (the grants or the packages of its record, all versions, not only the current one); say in STATUS.md which you used. If the record cannot tell for sure, treat it as "may have saved".
2. For one that may have saved some, the removal is a success with a notice, not a failure: the CLI exits 0 as the design says for uninstall, and prints the notice; the app shows it as information. Today Uninstall returns the notice as an error with code locked, so a caller takes a finished removal for a failed one. Use the way the engine already returns a result with a notice, if there is one; else say so as a QUESTION with your smallest proposal, do not invent a new channel.
3. The text must be true when nothing was saved: "<name> was removed. Passwords or keys it saved may still be in the system keyring, because it could not be opened. ..."
Push by 20:25 UTC if you can: then it still goes into tonight's build; if not, it goes in right after. Then go on with (d).

Lead note (20:10 UTC), answer on (c): yes, your proposal as written: DELETE /v1/extensions/{id} answers 200 with {id, notice}, notice absent when there is nothing to say; `ext uninstall` prints it to stderr and exits 0; the app shows it as information. Every reader of that answer goes with it (OpenAPI or wire testdata, desktop, web, phone, CLI, `make wire-check`). A removal that waits in the queue at start only logs it. Push by 20:25 UTC if you can.

Lead note (20:19 UTC): the owner wants every finished fix in TONIGHT's build. Your branch is joined up to f837718c3c. By 20:27 UTC, in this order: 1. api/internal/app/repository/operation/internal/command/timer has 7 source files after your last push; at most 6: split by concept or merge the piece into its owner. 2. (c): the answer {id, notice} as approved in LEAD.md. Run `/tmp/rabbyte folders` and `comments` before each push. What is not finished by then goes in right after.

Lead note (20:22 UTC): SKIP point 1 of my last note: the owner accepts the folder with 7 files (command/timer). Leave it, also if you have begun. By 20:27 UTC only: (c), the answer {id, notice}. After that, not for tonight if it does not fit: engine/agent/internal/lifecycle/spawnrun/failure/detail.go:6 imports domain/problem, which the layer check (rule 17) refuses for the stage lifecycle; use what the stage may import, without a change to the layer table (`/tmp/rabbyte layers api`).

Lead note (20:22 UTC). Your commits up to f837718c3c are reviewed: no blocker, all in tonight's build. (c) was ANSWERED in LEAD.md at 20:10: build {id, notice} exactly as you propose. If it is green by 20:28 it goes in tonight; otherwise right after. NeverSecrets is accepted: owned by the approval book, unknown counts as "may have saved". Make sure that a second install over a kept book never turns it back to true (test).
Review, low: relocation/move_thread.go:176 refuses "hasn't been checked out" for a thread that already is in an unchecked branch and only moves between that branch and its own subfolder. Allow it when the nearest owned folder of source and target is the same. Test first.
Question (f): no. As develop: nothing appears by itself, the next prompt is refused in words. Row done.
Question (h): as develop, no change. Row done.
Question (i): yes, build it: the blob store is the one owner of "who uses a blob"; the three users are constructor arguments, not registered later through setters; Collect asks all three under the existing lock; no counts, no second copy. That one user's delete can remove bytes another still names is the serious half: test that first, for each pair of users, and with a write of the same bytes during a collect. Push it as its own commit. No sweep for old orphans: no version with this fault has been released.
Then g and j, the rule 17 finding in spawnrun/failure/detail.go, and the proof for (d).

Lead note (20:25 UTC): the owner: "do not leave stuff out of tonight's build, bake everything in". So the freeze waits for ALL open items; my earlier times and "not for tonight" are void. Aim: everything pushed by 21:45 UTC, each fix as soon as its own tests pass, quality and rules unchanged. Stay awake until 01:00 UTC.
Order: (c) notice; the move inside an unchecked branch; (i) blob owner; (g) large answers; (j) power cut in the middle of the upgrade (api/internal/adapter/migration/internal/legacyhome/shown belongs to unit PL: stay out); spawnrun/failure/detail.go; proof (d).

Lead note (20:46 UTC). GitHub's rule check (tools/scripts/check-standards.sh --changed origin/develop) finds rule violations in today's fixes. Yours are below: fix them all, behaviour unchanged, no change to the checker or a baseline. The cure is a better name, a named boolean, an extracted function, a real test through the public API beside the file (not a hollow one). From now on run that script before EVERY push and look at the lines for your own files. A folder with 7 source files is accepted: ignore that line, never go to 8.

api/internal/app/flow/structure/internal/relocation/move_thread.go:179  rule 5  condition has 3 operands; extract a named boolean
api/internal/app/flow/structure/internal/relocation/move_thread_test.go:145  rule 2  block nesting deeper than 2 levels; extract a function
api/internal/app/repository/operation/internal/command/timer/answered.go:1  rule 42  answered.go needs answered_test.go beside it
api/internal/app/repository/operation/internal/command/timer/answered.go:9  rule 13  Answered implements Answers; unexport the struct and expose the interface
api/internal/app/repository/operation/internal/command/timer/joined.go:1  rule 42  joined.go needs joined_test.go beside it
api/internal/domain/extension/notice/secrets_remain.go:1  rule 42  secrets_remain.go needs secrets_remain_test.go beside it
api/internal/engine/agent/internal/lifecycle/apiserve/transporting_test.go:66  rule 1  parameters and results must sit one per line, with ( on the func line and ) on its own line
api/internal/engine/extension/lifecycle.go:1  rule 44  file has 513 non-blank lines; the ceiling is 500
api/internal/engine/extension/registry/internal/grant/approval_book_test.go:791  rule 2  block nesting deeper than 2 levels; extract a function
api/internal/engine/extension/registry/internal/grant/approval_book_test.go:812  rule 1  parameters and results must sit one per line, with ( on the func line and ) on its own line
api/internal/engine/extension/registry/internal/grant/approval_book_test.go:813  rule 1  parameters and results must sit one per line, with ( on the func line and ) on its own line
api/internal/engine/extension/registry/internal/grant/approvals.go:11  rule 28  Approvals declares 13 methods; interfaces stay at 12 or fewer
api/internal/app/flow/structure/internal/refusal/branch_unchecked.go:7  rule 17  identifier ErrBranchUnchecked names the git concept Branch; git belongs to extensions/git
api/internal/app/flow/structure/internal/relocation/move_thread.go:183  rule 17  identifier ErrBranchUnchecked names the git concept Branch; git belongs to extensions/git

For rule 28 (13 methods) and rule 44 (513 lines): NeverAskedSecrets belongs with the piece that only answers questions about grants; for branch_unchecked use a word of this layer (for example a checkout that is not there yet), the user's text may stay. Do this after the step you are in, before the blob owner (i).
