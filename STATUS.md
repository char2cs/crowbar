WORKING fault 7 (literal text in name/path fields); faults 1-6 committed
2026-12-24T15:45:40Z

QUESTION (open, does not block the other faults): fault 5, desktop SOURCE view. Typing in a locked file there is handled by the native Rust editor (app/desktop/app/src/panes/surface/editor/document/editor_panes.rs:152 access_of -> editorview Access::ReadOnly), which this unit must not edit. Should a desktop unit show "Read-only: this branch is locked" there on typing? The panes rich markdown view is fixed.

LEAD.md note 1 (fault 7): received, doing it now.
Done: faults 1-5 pushed to claude/ext-ui2.
