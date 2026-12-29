const DRAG_OR_MOVE: &str = "starts a drag or moves the window; nothing to click";
const SWALLOWS_PRESS: &str = "swallows the press; the element's own render registers the target";
const SHARED_HELPER: &str = "element comes from a shared helper that registers the target";
const DISMISSING_SCRIM: &str = "scrim that dismisses on press; Escape closes the same surface";

pub(crate) const EXEMPT: [(&str, &str); 36] = [
    (
        "app/src/shell/dialogs/creation/new_thread_modal.rs",
        DISMISSING_SCRIM,
    ),
    (
        "crates/editorview/src/look/chrome/goto_line.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/ideshell/src/tabbar/drag/carried_tab.rs",
        DRAG_OR_MOVE,
    ),
    ("crates/oobe/src/view.rs", DRAG_OR_MOVE),
    (
        "crates/settingsview/src/screen/pages/records/view.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/settingsview/src/screen/pages/rows.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/settingsview/src/screen/pages/shortcuts/row.rs",
        SHARED_HELPER,
    ),
    ("crates/sidebarview/src/column.rs", SWALLOWS_PRESS),
    (
        "crates/sidebarview/src/column/bar/header/space_marks.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/sidebarview/src/column/overview/host/rail/host_tab.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/column/overview/space/space_head.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/column/overview/space/space_head/space_name.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/sidebarview/src/column/overview/space/tail/tail_row.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/column/overview/view.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/column/window_ground.rs",
        DRAG_OR_MOVE,
    ),
    (
        "crates/sidebarview/src/panels/chats/row_kinds/operation/removing_row.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/panels/chats/row_kinds/tree_row/clicks.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/panels/chats/row_kinds/tree_row/editable_mark.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/sidebarview/src/panels/chats/row_elements/row_cluster.rs",
        SHARED_HELPER,
    ),
    (
        "crates/sidebarview/src/panels/chats/row_elements/pointer/row_focus.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/sidebarview/src/panels/chats/reorder/row/row_draggable.rs",
        DRAG_OR_MOVE,
    ),
    (
        "crates/sidebarview/src/panels/form/create_space/space_panel_parts.rs",
        SWALLOWS_PRESS,
    ),
    (
        "crates/sidebarview/src/panels/explorer/action/file_drag/file_draggable.rs",
        DRAG_OR_MOVE,
    ),
    (
        "crates/sidebarview/src/panels/explorer/tree/file_tree_row.rs",
        "builder is finished by a sibling function in the file that registers the target",
    ),
    (
        "crates/sidebarview/src/sidebar/geometry/layout.rs",
        DRAG_OR_MOVE,
    ),
    (
        "crates/sidebarview/src/sidebar/geometry/layout/floating.rs",
        DISMISSING_SCRIM,
    ),
    (
        "crates/terminalview/src/terminal_view.rs",
        "forwards the mouse to the terminal program",
    ),
    ("crates/ui/src/control/drag/window_drag.rs", DRAG_OR_MOVE),
    (
        "crates/ui/src/control/editor/text_area/view/render.rs",
        "places the caret in a text field; typing steps drive it",
    ),
    (
        "crates/ui/src/control/editor/text_input/view/render.rs",
        "places the caret in a text field; typing steps drive it",
    ),
    (
        "crates/ui/src/control/tabs/cell.rs",
        "builder is finished by a sibling function in the file that registers the target",
    ),
    (
        "crates/ui/src/display/floating/modal/dialog.rs",
        DISMISSING_SCRIM,
    ),
    (
        "crates/ui/src/display/floating/menu/native_menu.rs",
        "opens the native menu on a right press; menu steps drive it",
    ),
    (
        "crates/ui/src/display/floating/anchored/popup.rs",
        DISMISSING_SCRIM,
    ),
    (
        "crates/viewtabs/src/tab/member/member_strip.rs",
        DRAG_OR_MOVE,
    ),
    ("crates/viewtabs/src/tab_bar.rs", DRAG_OR_MOVE),
];
