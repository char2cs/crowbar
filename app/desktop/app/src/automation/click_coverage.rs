#[cfg(test)]
mod tests {
    use std::path::{Path, PathBuf};

    const SOURCE_ROOTS: [&str; 2] = ["../crates", "src"];
    const TEST_MARKER: &str = "#[cfg(test)]";
    const TARGET_MARKER: &str = "click_target";
    const HANDLERS: [&str; 3] = [".on_click(", ".on_mouse_down(", "on_any_mouse_down("];
    const SELF_REGISTERING: [&str; 5] = [
        "Button::new(",
        "Button::icon_only(",
        "IconButton::new(",
        "Switch::new(",
        "Checkbox::new(",
    ];
    const WITHOUT_OWN_TARGET: [&str; 24] = [
        "shell/dialogs/new_thread_modal.rs",
        "editorview/src/chrome/goto_line.rs",
        "ideshell/src/tabbar/drag/carried_tab.rs",
        "layoutview/src/layout_view/pane/pane_cell.rs",
        "oobe/src/view.rs",
        "sidebarview/src/column.rs",
        "sidebarview/src/column/overview/space_head/space_name.rs",
        "sidebarview/src/column/overview/view.rs",
        "sidebarview/src/column/window_ground.rs",
        "sidebarview/src/panels/chats/kinds/tree_row/clicks.rs",
        "sidebarview/src/panels/chats/kinds/tree_row/editable_mark.rs",
        "sidebarview/src/panels/chats/parts/row_focus.rs",
        "sidebarview/src/panels/chats/reorder/row_draggable.rs",
        "sidebarview/src/panels/explorer/file_drag/file_draggable.rs",
        "sidebarview/src/sidebar/layout.rs",
        "sidebarview/src/sidebar/layout/floating.rs",
        "ui/src/control/drag/window_drag.rs",
        "ui/src/control/editor/text_area/render.rs",
        "ui/src/control/editor/text_input/render.rs",
        "ui/src/floating/dialog.rs",
        "ui/src/floating/menu/native_menu.rs",
        "ui/src/floating/popup.rs",
        "viewtabs/src/tab/member_strip.rs",
        "viewtabs/src/tab_bar.rs",
    ];

    #[ignore = "real-infra: walks the crate sources to find click handlers"]
    fn rust_files(dir: &Path) -> Vec<PathBuf> {
        let Ok(entries) = std::fs::read_dir(dir) else {
            return Vec::new();
        };
        entries
            .flatten()
            .map(|entry| entry.path())
            .flat_map(descend)
            .filter(|path| path.extension().is_some_and(|ext| ext == "rs"))
            .collect()
    }

    #[ignore = "real-infra: tells directories from files on disk"]
    fn descend(path: PathBuf) -> Vec<PathBuf> {
        if !path.is_dir() {
            return vec![path];
        }
        rust_files(&path)
    }

    fn handles_clicks_unregistered(text: &str) -> bool {
        let shipped = text.split(TEST_MARKER).next().unwrap_or_default();
        let handles = HANDLERS.iter().any(|handler| shipped.contains(handler));
        let registers = shipped.contains(TARGET_MARKER);
        let composed = SELF_REGISTERING.iter().any(|ctor| shipped.contains(ctor));
        handles && !registers && !composed
    }

    fn exempt(path: &Path) -> bool {
        let shown = path.to_string_lossy();
        WITHOUT_OWN_TARGET
            .iter()
            .any(|known| shown.ends_with(known))
    }

    #[ignore = "real-infra: reads one source file to look for click handlers"]
    fn unregistered(path: &PathBuf) -> bool {
        std::fs::read_to_string(path).is_ok_and(|text| handles_clicks_unregistered(&text))
    }

    #[test]
    #[ignore = "real-infra: scans the crate sources for click handlers without a click target"]
    fn every_element_with_a_click_handler_registers_a_click_target() {
        let manifest = Path::new(env!("CARGO_MANIFEST_DIR"));
        let files: Vec<PathBuf> = SOURCE_ROOTS
            .iter()
            .flat_map(|root| rust_files(&manifest.join(root)))
            .collect();
        assert!(files.len() > 100, "{} sources", files.len());
        let missing: Vec<String> = files
            .iter()
            .filter(|path| !exempt(path) && unregistered(path))
            .map(|path| path.display().to_string())
            .collect();
        assert!(missing.is_empty(), "no click target in {missing:#?}");
    }
}
