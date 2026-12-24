QUESTION product fault (UF-TRE-15): a branch dragged onto another can stay on "Moving" for good. The write that sets the folder back to ready loses a revision conflict and is only logged (extensions/git/internal/integrate/run/run.go release(), "ready folders ... conflict (continuing)"; host/folder/port.go SetState is list-then-write). Seen 1 of 20 on ba5b2867b1. A fix needs an owner decision: a host call that sets only the state, or a retry on conflict (which the rules forbid). Who takes it?
2026-12-24T20:45:03Z
On ba5b2867b1: UF-EXT-05 passes 3/3 alone with the closed keyring (E3 fix). UF-REV-01 and UF-EXT-08: cause proven earlier (old secret probe, edfaba914, already in the base).

| flow | surface | result | cause | wrong | fix |
|---|---|---|---|---|---|
| UF-ONB-01 | api, shell | pass | secret probe failed extension.list | product | edfaba914 (base) |
| UF-EXT-03, 04, 07 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-SET-03, 06 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-GIT-23 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-WIN-03 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-REV-01 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-08 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-CMP-03 | shell, pane | pass | flow used mod+s to stash, removed on purpose by 671093800 | flow | 8d155ce44 |
| UF-EXT-05 | api, cli, shell | pass, both keyrings | uninstall purged secrets through an unopenable keyring | product | E3 c12e959050 (in join) |
| UF-TRE-15 | shell | 2 faults; flow fixed, product OPEN | (1) flow posted the move the drag was already making: 403 busy. (2) product: folder left busy after the move, see line 1 | flow + product | 1d825eec2 (flow only) |
| UF-CMP-03 stash restore | shell, pane | OPEN | a send the daemon refuses is recorded with Retry/Edit, not stashed; engine-error faults only the hooks socket (hook/internal/proxy/proxy.go:57), so app sends cannot be failed by a flow. Restore from + stays covered by unit tests only | flow/harness | not done |
