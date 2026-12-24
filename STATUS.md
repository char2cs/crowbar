FINISHED 37208b26d
2026-12-24 19:35 UTC

| fault | cause | fix commit | failing test | state |
|---|---|---|---|---|
| 1 | create request carried no level, model or effort; level written after launch | 83e6bc633 | creator, record route, draft-start/promote tests | done |
| 2 | move row, move apply and due state treated the root as a missing folder | bca448332 | move check, mover apply, due | done |
| 3 | user drops went through the placement that keeps a thread parent | 752e83d70 | place put_test, mover apply_test | done |
| 4 | FolderCall took only the space id | d7e4b0bcc | folder_retrier, folder_renamer, rule_call tests | done |
| 5 | row retry refused what the thread flow owns; a path-less owner write was refused on a folder holding threads | e6e574274 f85575fc2  | resumer_test, upsert_test | done; chat-retry path symptom not reproduced with the real git extension |
| 6 | nothing told the thread flow that its folder setup recovered; delete only cancelled open operations | 1c561b07e | reprovision, fail, tracking thread tests | done as the lead answered; not run against the real git extension yet |
| 7 | an exit before the turn began only settled the prompt, leaving nothing on screen | 796869987 | ledger command_test | done |
| 8 | a live runner took the prompt although the folder was gone; a delivered prompt whose carrier died was refused on replay | f4f73c9d7 | courier_test, replay_test | done |
| 9 | stops released their parks one by one and rows were forgotten before runners had exited | 80d692f76 | remover removing_test | a, b done; c left out: blobs are shared by ledger payloads, extension storage and folder icons with no owner index, needs a redesign |
| 10 | access log had no notion of the held-open hook route | 4b63e5eaf | middleware logging_test | done |
| 11 | the held operation records the extension's question as a failure | reverted | UF-GIT-17 and UF-GIT-21 expect the failed operation | LEFT OUT: QUESTION may those two flows expect a cancelled operation instead, or should the panes unit hide the toast? |
| 12 | refusals carried the whole error chain to the user | 3cd38310f | serve refusal_test, archive rejected_test | done |

## Checks, all on 37208b26d unless noted
| check | result |
|---|---|
| build and vet: noEmbed, noEmbed+testhooks, noEmbed+roundtrip | pass |
| go test -race, changed packages and dependents | pass on 7e8ab4532; after it one format line and the fault 11 revert, reverted packages rerun with -race: pass |
| golangci-lint --new-from-rev= on changed packages | 0 issues |
| make deadcode | clean |
| make wire-check | pass |
| make flows-pr | passed, 4 of 4 shards (failed on b96438764: UF-GIT-17 and UF-GIT-21, because of the fault 11 change, now reverted) |
| api/tests/flows/lint | pass |
| rabbyte go, comments, folders, tree api | 0 findings |
| panes tsc, eslint, prettier, knip, test:coverage, lint:doctor | pass (run before the last api-only commits; app/ unchanged since) |

## Review
First pass: no serious fault; three minor. Fixed: retry trigger while a second folder of the thread is still failed; leaves-first forgetting on delete.
Re-review: no new fault; one minor point stays open (first item below).

## Open
- 11: LEFT OUT. UF-GIT-17 and UF-GIT-21 wait for a failed discard operation. Either allow those two flows to expect a cancelled one (the engine fix is commit 09bfe7d4a, reverted by 37208b26d), or the panes unit hides the toast for a work-at-risk failure.
- 6: if a failed thread with sub-threads is deleted, its failed folder row can still stay (the two deletion events are handled concurrently).
- 6: if the second still-failed folder is removed (not made ready), no automatic retry fires; Retry remains.
- 6: Detach retry not run against the real git extension.
- 5: the chat-retry path symptom was not reproduced with the real git extension; fixed at the engine write that yields that message.
- 9c: tool payload blobs stay; the content store has no owner index (ledger refs, extension storage, folder icons). Needs a redesign.
- For the panes unit: move-marker.tsx shows no Retry for a failed move to the Space root (it requires a non-empty target).
- Fault 1: extension and tool thread creation has no level, model or effort to pass; defaults apply.
