QUESTION fault 6: after Detach, should the failed thread start by itself or only lose its failed mark? Going on with 8
2026-12-24 18:39 UTC

| fault | cause | fix commit | failing test | state |
|---|---|---|---|---|
| 1 | create request carried no level, model or effort; level written after launch | 83e6bc633 | creator, record route, draft-start/promote tests | done |
| 2 | move row, move apply and due state treated the root as a missing folder | bca448332 | move check, mover apply, due | done |
| 3 | user drops went through the placement that keeps a thread parent | 752e83d70 | place put_test, mover apply_test | done |
| 4 | FolderCall took only the space id | d7e4b0bcc | folder_retrier, folder_renamer, rule_call tests | done |
| 5 | row retry refused what the thread flow owns; a path-less owner write was refused on a folder holding threads | e6e574274 f85575fc2  | resumer_test, upsert_test | done; chat-retry path symptom not reproduced with the real git extension |
| 6 | Detach readies the folder but nothing tells the thread flow | | | QUESTION: after Detach, should the failed thread start by itself (develop's detach ends in a retry of the setup) or only drop the failure? |
| 7 | an exit before the turn began only settled the prompt, leaving nothing on screen | 796869987 | ledger command_test | done |
| 8 | | | | open |
| 9 | | | | open |
| 10 | access log had no notion of the held-open hook route | 4b63e5eaf | middleware logging_test | done |
| 11 | the held operation recorded the extension's question as a failure | 09bfe7d4a | stored_removals_test | done |
| 12 | refusals carried the whole error chain to the user | 3cd38310f | serve refusal_test, archive rejected_test | done |
