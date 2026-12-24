WORKING fault (d) proof with real git, then (e), (k)
2026-12-24 19:56 UTC

| fault | cause | fix commit | failing test | state |
|---|---|---|---|---|
| a | a top-level move records no target and the pane required one | 3db0e25de | move-marker.test.tsx | done |
| b | engine had no rule; only the desktop checked | 76a76980c | move_thread_test.go | done |
| c | a failed keyring purge blocked the removal | 143cb7d45 | vault_test.go, install_test.go, queue_drain_test.go | done |
| d | sibling deletions handled concurrently; a removed folder never re-checked the thread | 92cc8ce78 | thread_test.go, reprovision_test.go | fixed; real-git proof running |
| e | | | | open |
| k | | | | open (from lead note) |
| f | | | | open |
| g | | | | open |
| h | | | | open |
| i | | | | open |
| j | | | | open |
