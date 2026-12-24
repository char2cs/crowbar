QUESTION Fault 4: may the shell keep a closed chat tab's web view alive while it has queued prompts (needs a page-to-shell signal in app/panes, outside this unit), or should the outbox move out of the page? Work on the other faults continues.
2026-12-24T18:24Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 | Uninstall RecordAction had no confirm | - | header.rs uninstall_asks_first_and_says_what_goes | written, unverified | the confirmation dialog |
| 2 | hold_then/hold_for_modal searched the active Space only | - | held.rs an_item_of_a_row_in_another_space_is_held_and_run | written, unverified | Discard in Space library |
| 3 | main returned an error before any window | - | home_refusal.rs, halt_reason.rs | written, unverified | the window for a read-only home |
| 4 | outbox lives in the chat tab's web view; develop's is global and keeps sending after close | - | - | question, not fixed | - |
| 5-12 | - | - | - | open | - |
