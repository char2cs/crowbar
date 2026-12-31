mod action;
mod file_dialog_view;
mod files_context;
mod files_panel;
mod search;
mod tree;

pub(crate) use action::FileDragState;
pub(crate) use search::FileSearch;
pub(crate) use tree::FileList;

use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, InteractiveElement, IntoElement, ParentElement, Styled, Window, div,
};
use sidebar::{ClipMode, FolderWrites, MenuScope, ShellAnswers, Source};

use crate::panels::chats::{RowInput, Trailing};
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn menu_scope(&self) -> MenuScope {
        MenuScope {
            root: self.data.workspace_root(),
            chat: self.data.files_chat(),
            local: self.data.files_are_local(),
            writes: self.writes(),
            can_generate_image: self.data.can_generate_image(),
            answers: ShellAnswers::of(Rc::<dyn Source>::clone(&self.data)),
        }
    }

    fn writes(&self) -> FolderWrites {
        if self.data.files_locked() {
            return FolderWrites::Locked;
        }
        FolderWrites::Allowed
    }

    pub fn set_active_file(
        &mut self,
        path: Option<String>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.active_file == path {
            return;
        }
        self.tree.select_file(path.clone());
        self.active_file = path;
        cx.notify();
    }

    fn row_input(&self) -> Option<RowInput> {
        let edit = self.inline.as_ref()?;
        Some(RowInput {
            field: edit.input.clone(),
            error: edit.error.clone(),
            trailing: Trailing::Hidden,
        })
    }

    fn cut_paths(&self) -> Vec<String> {
        let staged = self.tree.files().clipboard();
        let root = self.data.workspace_root();
        let cut = staged.filter(|staged| staged.mode == ClipMode::Cut && staged.root == root);
        cut.map_or_else(Vec::new, |staged| staged.paths.clone())
    }

    fn highlighted(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<String> {
        let focused = self.files_focus.contains_focused(window, cx);
        let selected = self.tree.files().selected().filter(|_| focused);
        selected.map(str::to_owned)
    }

    fn panel_frame(
        &self,
        body: AnyElement,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let panel = div()
            .id("files-panel")
            .flex()
            .flex_col()
            .size_full()
            .track_focus(&self.files_focus)
            .on_key_down(cx.listener(Self::files_key))
            .on_drop(action::on_drop(&Self::row_handler(cx), String::new()))
            .children(self.file_search_box(cx))
            .child(div().flex_1().min_h_0().child(body));
        Self::window_ground(panel, cx).into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{ClipMode, FolderWrites};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_files_panel_renders_the_workspace_files(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        assert!(!sidebar.read_with(cx, |this, _| this.data.files().is_empty()));
    }

    fn started(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> bool {
        sidebar.read_with(cx, |this, _| this.inline.is_some())
    }

    fn input_is_focused(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> bool {
        let field = sidebar.read_with(cx, |this, _| {
            this.inline.as_ref().map(|edit| edit.input.clone())
        });
        let Some(field) = field else {
            return false;
        };
        let handle = field.read_with(cx, gpui::Focusable::focus_handle);
        cx.update(|window, _| handle.is_focused(window))
    }

    fn highlighted(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Option<String> {
        cx.update(|window, cx| sidebar.read(cx).highlighted(window, cx))
    }

    #[gpui::test]
    fn the_active_editor_tabs_file_takes_the_cursor_but_no_fill_while_the_tree_is_unfocused(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        sidebar.update(cx, |this, cx| {
            this.set_active_file(Some("src/lib.rs".into()), cx);
        });
        cx.run_until_parked();
        let cursor = sidebar.read_with(cx, |this, _| {
            this.tree.files().selected().map(str::to_owned)
        });
        assert_eq!(cursor.as_deref(), Some("src/lib.rs"));
        assert_eq!(highlighted(&sidebar, cx), None);
    }

    fn stage(mode: ClipMode) -> Intent {
        Intent::StageFile {
            path: "README.md".into(),
            mode,
        }
    }

    #[gpui::test]
    fn only_files_staged_by_cut_in_this_workspace_are_drawn_cut(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let cases = [(ClipMode::Cut, vec!["README.md"]), (ClipMode::Copy, vec![])];
        for (mode, want) in cases {
            sidebar.update_in(cx, |this, window, cx| this.apply(stage(mode), window, cx));
            let cut = sidebar.read_with(cx, |this, _| this.cut_paths());
            assert_eq!(cut, want, "{mode:?}");
        }
    }

    #[gpui::test]
    fn the_menu_scope_is_locked_while_the_files_are(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let writes = |cx: &mut gpui::VisualTestContext| {
            sidebar.read_with(cx, |this, _| this.menu_scope().writes)
        };
        assert_eq!(writes(cx), FolderWrites::Allowed);
        recorder.lock_files();
        assert_eq!(writes(cx), FolderWrites::Locked);
    }

    const FAR_BELOW_THE_ROWS: f32 = 700.0;

    fn right_click_at(
        y: f32,
        cx: &mut gpui::VisualTestContext,
    ) {
        let at = point(px(120.0), px(y));
        cx.simulate_mouse_down(at, gpui::MouseButton::Right, gpui::Modifiers::none());
        cx.simulate_mouse_up(at, gpui::MouseButton::Right, gpui::Modifiers::none());
        cx.run_until_parked();
    }

    fn files_open(
        cx: &mut TestAppContext,
        answer: Option<ui::MenuPath>,
    ) -> (Popped, gpui::Entity<Sidebar>, &mut gpui::VisualTestContext) {
        let popped = answer_menus_with(cx, answer);
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        (popped, sidebar, cx)
    }

    #[gpui::test]
    fn a_right_click_on_the_files_panel_asks_for_develops_native_menu(cx: &mut TestAppContext) {
        let (popped, _, cx) = files_open(cx, None);
        right_click_at(FAR_BELOW_THE_ROWS, cx);
        let popped = popped.borrow();
        let [request] = popped.as_slice() else {
            panic!("one native menu, got {popped:?}");
        };
        assert_eq!(
            menu_labels(&request.entries),
            [
                "New File",
                "New Folder",
                "Upload File",
                "Refresh",
                "Open All Files",
                "Collapse All",
                "Open in Terminal",
                "-",
                "Copy Path",
                "Copy Relative Path",
                "Reveal in Finder",
                "Copy",
                "Cut",
            ]
        );
        assert_eq!(request.at, point(px(120.0), px(FAR_BELOW_THE_ROWS)));
    }

    #[gpui::test]
    fn choosing_new_file_in_the_native_menu_opens_the_inline_input(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = files_open(cx, Some(vec![0]));
        right_click_at(FAR_BELOW_THE_ROWS, cx);
        assert!(started(&sidebar, cx), "New File opened no input");
        assert!(input_is_focused(&sidebar, cx));
    }

    #[gpui::test]
    fn a_click_on_the_empty_space_under_the_tree_clears_the_selection(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        sidebar.update(cx, |this, _| {
            this.tree.select_file(Some("README.md".into()));
        });
        cx.run_until_parked();
        cx.simulate_click(
            point(px(120.0), px(FAR_BELOW_THE_ROWS)),
            gpui::Modifiers::none(),
        );
        let selected = sidebar.read_with(cx, |this, _| {
            this.tree.files().selected().map(str::to_owned)
        });
        assert_eq!(selected, None);
    }
}
