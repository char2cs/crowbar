pub(in super::super) const EXEMPT: [(&str, &str); 35] = [
    (
        "app/src/shell/dialogs/new_thread_modal.rs",
        "scrim that dismisses on press; Escape closes the same surface",
    ),
    (
        "crates/editorview/src/chrome/goto_line.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/ideshell/src/tabbar/drag/carried_tab.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/oobe/src/view.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/settingsview/src/screen/pages/rows.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/settingsview/src/screen/pages/shortcuts/row.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/column.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/sidebarview/src/column/header/space_marks.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/sidebarview/src/column/overview/rail/host_tab.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/column/overview/space_head.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/column/overview/space_head/space_name.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/sidebarview/src/column/overview/tail/tail_row.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/column/overview/view.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/column/window_ground.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/sidebarview/src/panels/chats/kinds/removing_row.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/panels/chats/kinds/tree_row/clicks.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/panels/chats/kinds/tree_row/editable_mark.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/sidebarview/src/panels/chats/parts/row_cluster.rs",
        "element comes from a shared helper that registers the target",
    ),
    (
        "crates/sidebarview/src/panels/chats/parts/row_focus.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/sidebarview/src/panels/chats/reorder/row_draggable.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/sidebarview/src/panels/create_space/space_panel_parts.rs",
        "swallows the press; the element's own render registers the target",
    ),
    (
        "crates/sidebarview/src/panels/explorer/file_drag/file_draggable.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/sidebarview/src/panels/explorer/file_tree_row.rs",
        "builder is finished by a sibling function in the file that registers the target",
    ),
    (
        "crates/sidebarview/src/sidebar/layout.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/sidebarview/src/sidebar/layout/floating.rs",
        "scrim that dismisses on press; Escape closes the same surface",
    ),
    (
        "crates/terminalview/src/terminal_view.rs",
        "forwards the mouse to the terminal program",
    ),
    (
        "crates/ui/src/control/drag/window_drag.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/ui/src/control/editor/text_area/render.rs",
        "places the caret in a text field; typing steps drive it",
    ),
    (
        "crates/ui/src/control/editor/text_input/render.rs",
        "places the caret in a text field; typing steps drive it",
    ),
    (
        "crates/ui/src/control/tabs/cell.rs",
        "builder is finished by a sibling function in the file that registers the target",
    ),
    (
        "crates/ui/src/floating/dialog.rs",
        "scrim that dismisses on press; Escape closes the same surface",
    ),
    (
        "crates/ui/src/floating/menu/native_menu.rs",
        "opens the native menu on a right press; menu steps drive it",
    ),
    (
        "crates/ui/src/floating/popup.rs",
        "scrim that dismisses on press; Escape closes the same surface",
    ),
    (
        "crates/viewtabs/src/tab/member_strip.rs",
        "starts a drag or moves the window; nothing to click",
    ),
    (
        "crates/viewtabs/src/tab_bar.rs",
        "starts a drag or moves the window; nothing to click",
    ),
];
