WORKING faults 1,2,3,5,6 fixed with tests; next GUI verification, fault 4, fault 7
2026-12-24T15:55:13Z

QUESTION (fault 6, app/desktop/crates/webview/src/backend/native/linux/dialog/menu_popping.rs:20): the Move to... menu is a native popup, so it scrolls within the screen, not inside the window. Scrolling inside the window needs a menu drawn by the shell (a redesign). The list is now filtered to real places; do you want the drawn menu?
