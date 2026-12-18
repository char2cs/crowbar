#[cfg(test)]
mod tests {
    const HANDLERS: [&str; 3] = [".on_click(", ".on_mouse_down(", "on_any_mouse_down("];
    const TARGETS: [&str; 6] = [
        "click_target",
        "Button::new(",
        "Button::icon_only(",
        "IconButton::new(",
        "Switch::new(",
        "Checkbox::new(",
    ];
    const TEST_MARKER: &str = "#[cfg(test)]";
    const FUNCTION: [&str; 2] = ["fn ", "pub fn "];

    fn starts_function(line: &str) -> bool {
        let head = line.trim_start();
        let head = head.strip_prefix("pub(crate) ").unwrap_or(head);
        let head = head.strip_prefix("pub(super) ").unwrap_or(head);
        let head = head.strip_prefix("async ").unwrap_or(head);
        FUNCTION.iter().any(|start| head.starts_with(start))
    }

    fn registers(body: &[&str]) -> bool {
        let text = body.join("\n");
        TARGETS.iter().any(|marker| text.contains(marker))
    }

    fn first_handler(body: &[&str]) -> Option<usize> {
        body.iter()
            .position(|line| HANDLERS.iter().any(|handler| line.contains(handler)))
    }

    fn unregistered(text: &str) -> Vec<usize> {
        let shipped = text.split(TEST_MARKER).next().unwrap_or_default();
        let lines: Vec<&str> = shipped.lines().collect();
        let mut starts: Vec<usize> = (0..lines.len())
            .filter(|index| starts_function(lines[*index]))
            .collect();
        starts.push(lines.len());
        starts
            .windows(2)
            .filter_map(|span| {
                let body = &lines[span[0]..span[1]];
                let at = first_handler(body)?;
                (!registers(body)).then_some(span[0] + at + 1)
            })
            .collect()
    }

    const EXEMPT: [(&str, &str); 35] = [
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

    const SOURCES: [(&str, &str); 99] = [
        (
            "app/src/daemon/backend/projects_failed.rs",
            include_str!("../../../../daemon/backend/notice/projects_failed.rs"),
        ),
        (
            "app/src/panes/content/ide_menu/ide_menu_view.rs",
            include_str!("../../../../panes/surface/content/source/ide_menu/ide_menu_view.rs"),
        ),
        (
            "app/src/panes/editor/editor_panes/load/unavailable_panel.rs",
            include_str!(
                "../../../../panes/surface/editor/document/editor_panes/load/land/unavailable_panel.rs"
            ),
        ),
        (
            "app/src/shell/dialogs/prompts/file_prompt.rs",
            include_str!("../../../../shell/dialogs/prompt/prompts/file/file_prompt.rs"),
        ),
        (
            "app/src/shell/dialogs/prompts/name_prompt.rs",
            include_str!("../../../../shell/dialogs/prompt/prompts/name/name_prompt.rs"),
        ),
        (
            "app/src/shell/dialogs/new_thread_modal.rs",
            include_str!("../../../../shell/dialogs/creation/new_thread_modal.rs"),
        ),
        (
            "crates/browserbar/src/browser_bar.rs",
            include_str!("../../../../../../crates/browserbar/src/browser_bar.rs"),
        ),
        (
            "crates/editorview/src/chrome/goto_line.rs",
            include_str!("../../../../../../crates/editorview/src/chrome/goto_line.rs"),
        ),
        (
            "crates/editorview/src/editor_view/view_buttons.rs",
            include_str!("../../../../../../crates/editorview/src/editor_view/view_buttons.rs"),
        ),
        (
            "crates/editorview/src/editor_view/view_buttons/view_button.rs",
            include_str!(
                "../../../../../../crates/editorview/src/editor_view/view_buttons/view_button.rs"
            ),
        ),
        (
            "crates/folderimport/src/view/parts.rs",
            include_str!("../../../../../../crates/folderimport/src/view/parts.rs"),
        ),
        (
            "crates/folderpicker/src/tree/row_element.rs",
            include_str!("../../../../../../crates/folderpicker/src/tree/row_element.rs"),
        ),
        (
            "crates/folderpicker/src/view/panels.rs",
            include_str!("../../../../../../crates/folderpicker/src/view/panels.rs"),
        ),
        (
            "crates/ideshell/src/tabbar/drag/carried_tab.rs",
            include_str!("../../../../../../crates/ideshell/src/tabbar/drag/carried_tab.rs"),
        ),
        (
            "crates/ideshell/src/tabbar/tab/close_button.rs",
            include_str!("../../../../../../crates/ideshell/src/tabbar/tab/close_button.rs"),
        ),
        (
            "crates/ideshell/src/tabbar/tab/strip_tab.rs",
            include_str!("../../../../../../crates/ideshell/src/tabbar/tab/strip_tab.rs"),
        ),
        (
            "crates/ideshell/src/toprow/row_button.rs",
            include_str!("../../../../../../crates/ideshell/src/toprow/row_button.rs"),
        ),
        (
            "crates/layoutview/src/layout_view/layout_render.rs",
            include_str!("../../../../../../crates/layoutview/src/layout_view/layout_render.rs"),
        ),
        (
            "crates/layoutview/src/layout_view/leaf_cell.rs",
            include_str!("../../../../../../crates/layoutview/src/layout_view/leaf_cell.rs"),
        ),
        (
            "crates/layoutview/src/layout_view/pane/pane_cell.rs",
            include_str!("../../../../../../crates/layoutview/src/layout_view/pane/pane_cell.rs"),
        ),
        (
            "crates/layoutview/src/layout_view/pane/pane_handle.rs",
            include_str!("../../../../../../crates/layoutview/src/layout_view/pane/pane_handle.rs"),
        ),
        (
            "crates/oobe/src/view.rs",
            include_str!("../../../../../../crates/oobe/src/view.rs"),
        ),
        (
            "crates/oobe/src/view/add_space.rs",
            include_str!("../../../../../../crates/oobe/src/view/add_space.rs"),
        ),
        (
            "crates/pairing/src/offer_view.rs",
            include_str!("../../../../../../crates/pairing/src/offer_view.rs"),
        ),
        (
            "crates/pairing/src/stage_widgets.rs",
            include_str!("../../../../../../crates/pairing/src/stage_widgets.rs"),
        ),
        (
            "crates/settingsview/src/screen/pages/button_block.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/pages/button_block.rs"),
        ),
        (
            "crates/settingsview/src/screen/pages/records.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/pages/records.rs"),
        ),
        (
            "crates/settingsview/src/screen/pages/records/view.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/pages/records/view.rs"),
        ),
        (
            "crates/settingsview/src/screen/pages/rows.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/pages/rows.rs"),
        ),
        (
            "crates/settingsview/src/screen/pages/rows/controls/button.rs",
            include_str!(
                "../../../../../../crates/settingsview/src/screen/pages/rows/controls/button.rs"
            ),
        ),
        (
            "crates/settingsview/src/screen/pages/rows/controls/number.rs",
            include_str!(
                "../../../../../../crates/settingsview/src/screen/pages/rows/controls/number.rs"
            ),
        ),
        (
            "crates/settingsview/src/screen/pages/rows/controls/segmented/segment.rs",
            include_str!(
                "../../../../../../crates/settingsview/src/screen/pages/rows/controls/segmented/segment.rs"
            ),
        ),
        (
            "crates/settingsview/src/screen/pages/rows/reset_button.rs",
            include_str!(
                "../../../../../../crates/settingsview/src/screen/pages/rows/reset_button.rs"
            ),
        ),
        (
            "crates/settingsview/src/screen/pages/shortcuts/row.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/pages/shortcuts/row.rs"),
        ),
        (
            "crates/settingsview/src/screen/rail.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/rail.rs"),
        ),
        (
            "crates/settingsview/src/screen/rail/item.rs",
            include_str!("../../../../../../crates/settingsview/src/screen/rail/item.rs"),
        ),
        (
            "crates/sidebarview/src/column.rs",
            include_str!("../../../../../../crates/sidebarview/src/column.rs"),
        ),
        (
            "crates/sidebarview/src/column/footer.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/footer.rs"),
        ),
        (
            "crates/sidebarview/src/column/header/space_button.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/header/space_button.rs"),
        ),
        (
            "crates/sidebarview/src/column/header/space_marks.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/header/space_marks.rs"),
        ),
        (
            "crates/sidebarview/src/column/overview/rail.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/overview/rail.rs"),
        ),
        (
            "crates/sidebarview/src/column/overview/rail/host_tab.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/column/overview/rail/host_tab.rs"
            ),
        ),
        (
            "crates/sidebarview/src/column/overview/search/hit_row.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/column/overview/search/hit_row.rs"
            ),
        ),
        (
            "crates/sidebarview/src/column/overview/search/search_field.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/column/overview/search/search_field.rs"
            ),
        ),
        (
            "crates/sidebarview/src/column/overview/space_head.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/overview/space_head.rs"),
        ),
        (
            "crates/sidebarview/src/column/overview/space_head/space_name.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/column/overview/space_head/space_name.rs"
            ),
        ),
        (
            "crates/sidebarview/src/column/overview/tail/tail_row.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/column/overview/tail/tail_row.rs"
            ),
        ),
        (
            "crates/sidebarview/src/column/overview/view.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/overview/view.rs"),
        ),
        (
            "crates/sidebarview/src/column/space_icon/icon_editor.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/column/space_icon/icon_editor.rs"
            ),
        ),
        (
            "crates/sidebarview/src/column/window_ground.rs",
            include_str!("../../../../../../crates/sidebarview/src/column/window_ground.rs"),
        ),
        (
            "crates/sidebarview/src/panels/chats/kinds/notice_row.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/kinds/notice_row.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/kinds/operation_row.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/kinds/operation_row.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/kinds/removing_row.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/kinds/removing_row.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/kinds/tree_foot.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/kinds/tree_foot.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/kinds/tree_row/clicks.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/kinds/tree_row/clicks.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/kinds/tree_row/editable_mark.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/kinds/tree_row/editable_mark.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/parts/row_cluster.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/parts/row_cluster.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/parts/row_focus.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/parts/row_focus.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/parts/row_shell.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/parts/row_shell.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/chats/reorder/row_draggable.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/chats/reorder/row_draggable.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/create_space.rs",
            include_str!("../../../../../../crates/sidebarview/src/panels/create_space.rs"),
        ),
        (
            "crates/sidebarview/src/panels/create_space/space_panel_parts.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/create_space/space_panel_parts.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/explorer/file_drag/file_draggable.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/explorer/file_drag/file_draggable.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/explorer/file_tree_row.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/explorer/file_tree_row.rs"
            ),
        ),
        (
            "crates/sidebarview/src/panels/explorer/files_panel.rs",
            include_str!("../../../../../../crates/sidebarview/src/panels/explorer/files_panel.rs"),
        ),
        (
            "crates/sidebarview/src/panels/explorer/search/filter_button.rs",
            include_str!(
                "../../../../../../crates/sidebarview/src/panels/explorer/search/filter_button.rs"
            ),
        ),
        (
            "crates/sidebarview/src/sidebar/layout.rs",
            include_str!("../../../../../../crates/sidebarview/src/sidebar/layout.rs"),
        ),
        (
            "crates/sidebarview/src/sidebar/layout/floating.rs",
            include_str!("../../../../../../crates/sidebarview/src/sidebar/layout/floating.rs"),
        ),
        (
            "crates/terminalview/src/search_bar/card.rs",
            include_str!("../../../../../../crates/terminalview/src/search_bar/card.rs"),
        ),
        (
            "crates/terminalview/src/terminal_view.rs",
            include_str!("../../../../../../crates/terminalview/src/terminal_view.rs"),
        ),
        (
            "crates/themepicker/src/controls/picker_button.rs",
            include_str!("../../../../../../crates/themepicker/src/controls/picker_button.rs"),
        ),
        (
            "crates/themepicker/src/dot_field/field_view.rs",
            include_str!("../../../../../../crates/themepicker/src/dot_field/field_view.rs"),
        ),
        (
            "crates/themepicker/src/opacity_wave/wave_view.rs",
            include_str!("../../../../../../crates/themepicker/src/opacity_wave/wave_view.rs"),
        ),
        (
            "crates/themepicker/src/swatches/swatch_row.rs",
            include_str!("../../../../../../crates/themepicker/src/swatches/swatch_row.rs"),
        ),
        (
            "crates/themepicker/src/texture_knob/knob_handle.rs",
            include_str!("../../../../../../crates/themepicker/src/texture_knob/knob_handle.rs"),
        ),
        (
            "crates/themepicker/src/texture_knob/knob_view.rs",
            include_str!("../../../../../../crates/themepicker/src/texture_knob/knob_view.rs"),
        ),
        (
            "crates/ui/src/control/button.rs",
            include_str!("../../../../../../crates/ui/src/control/button.rs"),
        ),
        (
            "crates/ui/src/control/drag/window_drag.rs",
            include_str!("../../../../../../crates/ui/src/control/drag/window_drag.rs"),
        ),
        (
            "crates/ui/src/control/editor/text_area/render.rs",
            include_str!("../../../../../../crates/ui/src/control/editor/text_area/render.rs"),
        ),
        (
            "crates/ui/src/control/editor/text_input/render.rs",
            include_str!("../../../../../../crates/ui/src/control/editor/text_input/render.rs"),
        ),
        (
            "crates/ui/src/control/icon_button.rs",
            include_str!("../../../../../../crates/ui/src/control/icon_button.rs"),
        ),
        (
            "crates/ui/src/control/tabs/cell.rs",
            include_str!("../../../../../../crates/ui/src/control/tabs/cell.rs"),
        ),
        (
            "crates/ui/src/control/toggle/checkbox.rs",
            include_str!("../../../../../../crates/ui/src/control/toggle/checkbox.rs"),
        ),
        (
            "crates/ui/src/control/toggle/switch.rs",
            include_str!("../../../../../../crates/ui/src/control/toggle/switch.rs"),
        ),
        (
            "crates/ui/src/display/stage_panel/stage_action.rs",
            include_str!("../../../../../../crates/ui/src/display/stage_panel/stage_action.rs"),
        ),
        (
            "crates/ui/src/display/stage_panel/stage_header.rs",
            include_str!("../../../../../../crates/ui/src/display/stage_panel/stage_header.rs"),
        ),
        (
            "crates/ui/src/display/toast/close.rs",
            include_str!("../../../../../../crates/ui/src/display/toast/close.rs"),
        ),
        (
            "crates/ui/src/display/toast/toast_queue/view.rs",
            include_str!("../../../../../../crates/ui/src/display/toast/toast_queue/view.rs"),
        ),
        (
            "crates/ui/src/floating/dialog.rs",
            include_str!("../../../../../../crates/ui/src/floating/dialog.rs"),
        ),
        (
            "crates/ui/src/floating/dialog/close_button.rs",
            include_str!("../../../../../../crates/ui/src/floating/dialog/close_button.rs"),
        ),
        (
            "crates/ui/src/floating/menu/native_menu.rs",
            include_str!("../../../../../../crates/ui/src/floating/menu/native_menu.rs"),
        ),
        (
            "crates/ui/src/floating/menu/trigger/dropdown_menu.rs",
            include_str!("../../../../../../crates/ui/src/floating/menu/trigger/dropdown_menu.rs"),
        ),
        (
            "crates/ui/src/floating/popover.rs",
            include_str!("../../../../../../crates/ui/src/floating/popover.rs"),
        ),
        (
            "crates/ui/src/floating/popup.rs",
            include_str!("../../../../../../crates/ui/src/floating/popup.rs"),
        ),
        (
            "crates/viewtabs/src/tab.rs",
            include_str!("../../../../../../crates/viewtabs/src/tab.rs"),
        ),
        (
            "crates/viewtabs/src/tab/member_strip.rs",
            include_str!("../../../../../../crates/viewtabs/src/tab/member_strip.rs"),
        ),
        (
            "crates/viewtabs/src/tab_bar.rs",
            include_str!("../../../../../../crates/viewtabs/src/tab_bar.rs"),
        ),
        (
            "crates/viewtabs/src/tab_bar/render.rs",
            include_str!("../../../../../../crates/viewtabs/src/tab_bar/render.rs"),
        ),
        (
            "crates/viewtabs/src/tab_bar/slot.rs",
            include_str!("../../../../../../crates/viewtabs/src/tab_bar/slot.rs"),
        ),
    ];

    fn exempt(path: &str) -> bool {
        EXEMPT.iter().any(|(known, _)| *known == path)
    }

    #[test]
    fn scanner_flags_each_function_without_a_target() {
        let cases: [(&str, Vec<usize>); 6] = [
            (
                "fn a() {\n    div().on_click(go).click_target()\n}\n",
                vec![],
            ),
            (
                "fn a() {\n    Button::new(id, label).on_click(go)\n}\n",
                vec![],
            ),
            ("fn a() {\n    div().on_click(go)\n}\n", vec![2]),
            (
                "fn a() {\n    div().click_target()\n}\nfn b() {\n    div().on_mouse_down(m)\n}\n",
                vec![5],
            ),
            (
                "fn a() {}\n#[cfg(test)]\nmod t {\n    fn t() { div().on_click(go) }\n}\n",
                vec![],
            ),
            (
                "fn a() {\n    div().on_click(go)\n}\nfn b() {\n    div().on_click(go)\n}\n",
                vec![2, 5],
            ),
        ];
        for (text, want) in cases {
            assert_eq!(unregistered(text), want, "{text}");
        }
    }

    #[test]
    fn every_click_handler_registers_a_click_target_or_is_justified() {
        let missing: Vec<String> = SOURCES
            .iter()
            .filter(|(path, _)| !exempt(path))
            .flat_map(|(path, text)| {
                unregistered(text)
                    .into_iter()
                    .map(move |line| format!("{path}:{line}"))
            })
            .collect();
        assert!(missing.is_empty(), "no click target: {missing:#?}");
    }

    #[test]
    fn every_exemption_is_still_needed() {
        for (path, reason) in EXEMPT {
            let (_, text) = SOURCES
                .iter()
                .find(|(known, _)| *known == path)
                .unwrap_or_else(|| panic!("{path} is not scanned"));
            assert!(!reason.is_empty(), "{path}");
            assert!(!unregistered(text).is_empty(), "{path} no longer needs it");
        }
    }
}
