WORKING final checks on 7e8ab4532, re-review
2026-12-24 19:05 UTC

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
| 11 | the held operation recorded the extension's question as a failure | 09bfe7d4a | stored_removals_test | done |
| 12 | refusals carried the whole error chain to the user | 3cd38310f | serve refusal_test, archive rejected_test | done |
