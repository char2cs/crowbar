WORKING all static/unit checks green on fd34b8b05; rerunning flows and GUI table, writing report
2026-12-24T17:10:25Z

QUESTION (fault 6, app/desktop/crates/webview/src/backend/native/linux/dialog/menu_popping.rs:20): the Move to... menu is a native popup, so it scrolls within the screen, not inside the window. Scrolling inside the window needs a menu drawn by the shell (a redesign). The list is now filtered to real places; do you want the drawn menu?

QUESTION (api/internal/app/repository/folder/internal/command/place/put.go:45, keepingParent): a thread that is already a sub-thread (including one dropped onto a branch or repo row) keeps its thread parent when moved into a user folder, so it stays where it was on screen. TestPlaceThread_AMovedSubThreadKeepsItsParent asserts this on purpose. Should a user's drop into a folder detach it from its parent thread (needs a way for a move to say "no parent")?

LEAD.md read: aiming FINISHED before 19:00 UTC; every finished fix is pushed as its own commit.
