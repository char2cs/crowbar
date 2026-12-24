WORKING checks and review (a04de8d19)
2026-12-24T16:35:28Z

QUESTION (open, will be in the final report): fault 5, desktop SOURCE view. Typing in a locked file there goes to the native Rust editor (app/desktop/app/src/panes/surface/editor/document/editor_panes.rs:155 access_of), which this unit must not edit. Should a desktop unit show "Read-only: this branch is locked" there on typing?

LEAD.md note 1 (fault 7): done and pushed (4967b7c14).
Done: faults 1-7 pushed to claude/ext-ui2 (a04de8d19). Now: full checks and one review.
