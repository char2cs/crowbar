use std::rc::Rc;

use gpui::{
    AnyElement, App, ClickEvent, Context, Hsla, InteractiveElement, IntoElement, ParentElement,
    Pixels, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Expansion, FileKind, FolderPhase};
use ui::Theme;
use ui::stroke;
use ui::{ClickTarget as _, ContextMenu, ScrollArea};

use crate::panels::explorer::action::file_menu;
use crate::panels::explorer::files_context::FilesContext;
use crate::panels::explorer::tree::FileList;
use crate::panels::explorer::tree::FileTreeEntry;
use crate::panels::explorer::tree::TreeLook;
use crate::panels::explorer::tree::{BeneathStack, top_row};
use crate::panels::explorer::tree::{MOVED_OR_DELETED, THIS_FOLDER, cannot_read};
use crate::panels::list::panel_message;
use crate::panels::{Extents, VirtualRows};
use crate::sidebar::SPACE_XS;
use crate::sidebar::Sidebar;

const ROOT_STRIP: f32 = 48.0;
const NO_MATCH: &str = "No matching files";
const STACK_RULE_ALPHA: f32 = 0.406;

fn empty_message(
    phase: FolderPhase,
    root: Option<&str>,
) -> SharedString {
    match phase {
        FolderPhase::NoFolder => "No folder open".into(),
        FolderPhase::Loading => "Loading files…".into(),
        FolderPhase::Listed => "Folder is empty".into(),
        FolderPhase::Unreadable => unreadable(root),
    }
}

fn unreadable(root: Option<&str>) -> SharedString {
    let folder = root.unwrap_or(THIS_FOLDER);
    format!("{} {MOVED_OR_DELETED}", cannot_read(folder)).into()
}

fn root_entry() -> FileTreeEntry {
    FileTreeEntry {
        path: String::new(),
        name: String::new(),
        depth: 0,
        kind: FileKind::Directory(Expansion::Expanded),
        badges: Vec::new(),
        counts: None,
    }
}

impl Sidebar {
    pub(crate) fn files_panel(
        &mut self,
        ground: Hsla,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let phase = self.data.folder_phase();
        let root = self.data.workspace_root();
        let said = empty_message(phase, root.as_deref());
        if phase == FolderPhase::NoFolder {
            return panel_message(said, window, cx);
        }
        let list = self.file_list();
        if list.listed == 0 {
            return panel_message(said, window, cx);
        }
        if list.rows.is_empty() {
            return self.panel_frame(panel_message(NO_MATCH, window, cx), cx);
        }
        let context = self.files_context(&list, window, cx);
        let root_menu = file_menu(&root_entry(), &context.scope, &context.handler);
        let strip = Self::root_strip(root_menu, cx);
        let stack = self.sticky_stack(&context, &list, (window, cx));
        let covered = stack.as_ref().map_or(Pixels::ZERO, |(_, height)| *height);
        let extents = Extents::Uniform {
            pitch: context.look.height,
            count: list.len(),
        };
        let rows = VirtualRows::new(extents, move |range, _, _| context.window(&list, range));
        let list = div()
            .flex()
            .flex_col()
            .min_h_full()
            .py(SPACE_XS)
            .child(rows)
            .child(strip);
        let list = BeneathStack::new(list, &self.scrolls.files, covered);
        let scroll = ScrollArea::new("files-scroll", &self.scrolls.files, list);
        let stack = stack.map(|(stack, _)| stack.bg(ground));
        let body = div().relative().size_full().child(scroll).children(stack);
        let body = self.file_drop_area(body, window, cx);
        self.scroll_files_edge(window);
        self.panel_frame(body.into_any_element(), cx)
    }

    fn files_context(
        &self,
        list: &FileList,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> FilesContext {
        let query = self.search.as_ref().map(|search| search.query.as_str());
        FilesContext {
            handler: Self::row_handler(cx),
            scope: Rc::new(self.menu_scope()),
            editing: self.tree.editing().clone(),
            input: self.row_input(),
            selected: self.highlighted(window, cx),
            cut: self.cut_paths(),
            copied: self.copied.clone(),
            target: self.file_drag.target(),
            look: TreeLook::of(list.view(), query).scaled(Theme::of(window, cx).ui_scale()),
        }
    }

    fn sticky_stack(
        &self,
        context: &FilesContext,
        list: &FileList,
        (window, cx): (&Window, &App),
    ) -> Option<(gpui::Div, Pixels)> {
        let scrolled = -f32::from(self.scrolls.files.offset().y) - f32::from(SPACE_XS);
        let top = top_row(scrolled, (context.look.height, list.len()));
        let stuck = context.stuck(list, top);
        if stuck.is_empty() {
            return None;
        }
        let palette = Theme::of(window, cx).palette(ui::Surface::Chrome);
        let stack = div()
            .absolute()
            .top_0()
            .left_0()
            .right_0()
            .debug_selector(|| "sticky-ancestors".into());
        let rule = palette.border().opacity(STACK_RULE_ALPHA);
        let height = px(context.look.height) * stuck.len() + stroke::HAIRLINE;
        let stack = stack
            .border_b(stroke::HAIRLINE)
            .border_color(rule)
            .children(stuck);
        Some((stack, height))
    }

    fn root_strip(
        root_menu: Vec<ui::MenuItem>,
        cx: &mut Context<'_, Self>,
    ) -> ContextMenu {
        let clear = cx.listener(|this, _: &ClickEvent, _, cx| {
            this.tree.select_file(None);
            cx.notify();
        });
        let blank = div()
            .id("files-blank")
            .absolute()
            .inset_0()
            .click_target()
            .on_click(clear);
        ContextMenu::new("files-root-menu", blank, root_menu)
            .flex_1()
            .min_h(px(ROOT_STRIP))
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{ScrollDelta, ScrollEvent};
    use sidebar::{FileKind, FileRow, FolderPhase};

    use crate::sidebar::Sidebar;
    use crate::test_support::Recorder;
    use crate::test_support::prelude::*;

    const MANY: usize = 100_000;
    const HEIGHT: f32 = 26.0;
    const LIST_HEIGHT: f32 = 2_600_000.0;

    fn numbered(count: usize) -> Vec<FileRow> {
        (0..count)
            .map(|nth| FileRow {
                path: nth.to_string(),
                name: nth.to_string(),
                depth: 0,
                kind: FileKind::File,
                badges: Vec::new(),
            })
            .collect()
    }

    fn files_listed(
        cx: &mut TestAppContext,
        count: usize,
    ) -> (
        Rc<Recorder>,
        gpui::Entity<Sidebar>,
        &mut gpui::VisualTestContext,
    ) {
        let data = DemoShell::reference().with_files(numbered(count));
        let (recorder, sidebar, cx) = open(cx, data);
        recorder.at_files_stamp(1);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        (recorder, sidebar, cx)
    }

    fn scroll_by(
        pixels: f32,
        cx: &mut gpui::VisualTestContext,
    ) {
        cx.simulate_event(ScrollEvent {
            position: point(px(120.0), px(300.0)),
            delta: ScrollDelta::Pixels(point(px(0.0), px(-pixels))),
            ..ScrollEvent::default()
        });
        cx.run_until_parked();
    }

    fn built(
        nth: usize,
        cx: &mut gpui::VisualTestContext,
    ) -> bool {
        let selector: &'static str = Box::leak(format!("file-row-{nth}").into_boxed_str());
        cx.debug_bounds(selector).is_some()
    }

    #[gpui::test]
    fn with_a_hundred_thousand_files_only_the_rows_in_view_are_built(cx: &mut TestAppContext) {
        let (_, _, cx) = files_listed(cx, MANY);
        let first = cx.debug_bounds("file-row-0").expect("the first file");
        let second = cx.debug_bounds("file-row-1").expect("the second file");
        assert_eq!(f32::from(second.top() - first.top()), HEIGHT);
        assert!(!built(MANY - 1, cx));
    }

    #[gpui::test]
    fn the_file_rows_grow_with_the_ui_font_size(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = files_listed(cx, 3);
        cx.update(|_, cx| ui::Theme::default().with_ui_font_size(24.0).install(cx));
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        let first = cx.debug_bounds("file-row-0").expect("the first file");
        let second = cx.debug_bounds("file-row-1").expect("the second file");
        let pitch = f32::from(second.top() - first.top());
        assert_eq!(pitch.round(), (HEIGHT * 1.6).round());
    }

    #[gpui::test]
    fn a_folder_that_shut_has_one_row_saying_so_as_tall_as_the_others(cx: &mut TestAppContext) {
        let mut rows = numbered(2);
        rows[1].kind = FileKind::Unreadable;
        let data = DemoShell::reference().with_files(rows);
        let (recorder, sidebar, cx) = open(cx, data);
        recorder.at_files_stamp(1);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        let note = cx.debug_bounds("shut-note").expect("the note");
        let row = cx.debug_bounds("file-row-1").expect("its row");
        assert_eq!(f32::from(row.size.height), HEIGHT);
        assert!(note.size.height <= row.size.height, "{note:?}");
    }

    #[gpui::test]
    fn scrolling_far_down_builds_the_rows_there(cx: &mut TestAppContext) {
        let (_, _, cx) = files_listed(cx, MANY);
        scroll_by(LIST_HEIGHT, cx);
        assert!(built(MANY - 1, cx), "the last file");
        assert!(!built(0, cx), "the first file is far above");
    }

    #[gpui::test]
    fn a_redraw_lists_the_files_again_only_after_a_change(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = files_listed(cx, 50);
        let listed = recorder.files_read();
        assert!(listed > 0);
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert_eq!(recorder.files_read(), listed, "a redraw alone");
        recorder.at_files_stamp(2);
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert_eq!(recorder.files_read(), listed + 1, "after the stamp moved");
    }

    #[gpui::test]
    fn a_source_without_a_stamp_lists_the_files_on_every_redraw(cx: &mut TestAppContext) {
        let data = DemoShell::reference().with_files(numbered(10));
        let (recorder, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        let listed = recorder.files_read();
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert!(
            recorder.files_read() > listed,
            "nothing says they are unchanged"
        );
    }

    #[gpui::test]
    fn a_redraw_keeps_the_very_list_it_drew_until_the_view_changes(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = files_listed(cx, 50);
        let held = sidebar.read_with(cx, |this, _| this.lists.files.clone());
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        let again = sidebar.read_with(cx, |this, _| this.lists.files.clone());
        let same = held
            .zip(again)
            .is_some_and(|(held, again)| Rc::ptr_eq(&held, &again));
        assert!(same, "a redraw rebuilt the list");
    }

    #[gpui::test]
    fn the_end_key_selects_the_last_of_a_hundred_thousand_files(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = files_listed(cx, MANY);
        sidebar.update_in(cx, |this, window, cx| window.focus(&this.files_focus, cx));
        cx.simulate_keystrokes("end");
        cx.run_until_parked();
        let selected = sidebar.read_with(cx, |this, _| {
            this.tree.files().selected().map(str::to_owned)
        });
        assert_eq!(selected, Some((MANY - 1).to_string()));
    }

    #[gpui::test]
    fn a_folder_stays_pinned_while_its_far_rows_scroll_by(cx: &mut TestAppContext) {
        let mut files = numbered(MANY);
        for file in &mut files {
            file.path = format!("d/{}", file.path);
            file.depth = 1;
        }
        let expanded = FileKind::Directory(sidebar::Expansion::Expanded);
        let dir = FileRow {
            path: "d".into(),
            name: "d".into(),
            depth: 0,
            kind: expanded,
            badges: Vec::new(),
        };
        files.insert(0, dir);
        let data = DemoShell::reference().with_files(files);
        let (recorder, sidebar, cx) = open(cx, data);
        recorder.at_files_stamp(1);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        scroll_by(LIST_HEIGHT / 2.0, cx);
        assert!(
            cx.debug_bounds("sticky-ancestors").is_some(),
            "the folder is pinned"
        );
        let first = cx.debug_bounds("file-row-d/0");
        assert!(first.is_none(), "the first rows are far above");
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

    fn typed(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Option<String> {
        let field = sidebar.read_with(cx, |this, _| {
            this.inline.as_ref().map(|edit| edit.input.clone())
        })?;
        Some(field.read_with(cx, |field, _| field.text().to_owned()))
    }

    #[gpui::test]
    fn an_inline_rename_survives_scrolling_the_row_out_of_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = files_listed(cx, MANY);
        sidebar.update_in(cx, |this, window, cx| {
            this.start_file_rename("0".into(), window, cx);
        });
        cx.run_until_parked();
        cx.simulate_input("ab");
        let before = typed(&sidebar, cx);
        scroll_by(LIST_HEIGHT / 2.0, cx);
        assert!(!built(0, cx), "the row scrolled out of view");
        assert_eq!(typed(&sidebar, cx), before, "the text is kept");
        assert!(input_is_focused(&sidebar, cx), "the input keeps focus");
        let sent = recorder.sent();
        let renamed = sent
            .iter()
            .any(|command| matches!(command, Command::RenameFile { .. }));
        assert!(!renamed, "leaving the view is no commit: {sent:?}");
        scroll_by(-LIST_HEIGHT, cx);
        assert!(built(0, cx), "the row is back");
        cx.simulate_input("c");
        let after = typed(&sidebar, cx).unwrap_or_default();
        let kept = before.unwrap_or_default();
        assert_eq!(after, format!("{kept}c"), "typing goes on where it stopped");
    }

    #[test]
    fn an_empty_panel_says_whether_a_folder_is_open_loading_or_empty() {
        let said = [
            FolderPhase::NoFolder,
            FolderPhase::Loading,
            FolderPhase::Listed,
            FolderPhase::Unreadable,
        ]
        .map(|phase| super::empty_message(phase, Some("/work/gone")));
        assert_eq!(
            said,
            [
                "No folder open",
                "Loading files…",
                "Folder is empty",
                "Crowbar cannot read /work/gone. It may have been moved or deleted."
            ]
        );
    }

    const SHORT_WINDOW: f32 = 200.0;
    const PART_WAY_DOWN: f32 = 45.0;
    const DEVICE_PIXEL: f32 = 1.5;

    fn of_row(
        painted: gpui::Bounds<gpui::ScaledPixels>,
        (row, scale): (gpui::Bounds<gpui::Pixels>, f32),
    ) -> bool {
        let near = |a: f32, b: gpui::Pixels| (a - f32::from(b) * scale).abs() < DEVICE_PIXEL;
        near(painted.origin.x.0, row.left())
            && near(painted.origin.y.0, row.top())
            && near(painted.size.height.0, row.size.height)
    }

    fn painted_tops(
        row: gpui::Bounds<gpui::Pixels>,
        cx: &mut gpui::VisualTestContext,
    ) -> Vec<f32> {
        cx.update(|window, _| {
            let scale = window.scale_factor();
            let quads = window.painted_quads().into_iter();
            let fills = quads.filter(|quad| of_row(quad.bounds, (row, scale)));
            let shown = fills.map(|quad| quad.bounds.intersect(&quad.content_mask.bounds));
            shown.map(|shown| shown.origin.y.0 / scale).collect()
        })
    }

    #[gpui::test]
    fn a_scrolled_row_is_not_painted_beneath_the_pinned_folders(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.simulate_resize(gpui::size(px(1200.0), px(SHORT_WINDOW)));
        cx.run_until_parked();
        sidebar.update_in(cx, |this, window, cx| {
            let third = this.visible_files()[2].path.clone();
            this.tree.select_file(Some(third));
            window.focus(&this.files_focus, cx);
            let offset = point(px(0.0), px(-PART_WAY_DOWN));
            this.scrolls.files.set_offset(offset);
            cx.notify();
        });
        cx.run_until_parked();
        let stack = cx
            .debug_bounds("sticky-ancestors")
            .expect("a pinned folder");
        let row = cx.debug_bounds("file-selected").expect("the selected row");
        assert!(
            row.top() < stack.bottom() && stack.bottom() < row.bottom(),
            "the row straddles the stack's edge: {row:?} {stack:?}"
        );
        let tops = painted_tops(row, cx).into_iter();
        let first = tops.fold(f32::INFINITY, f32::min);
        assert!(
            (first - f32::from(stack.bottom())).abs() < DEVICE_PIXEL,
            "painted from {first}, stack ends at {:?}",
            stack.bottom()
        );
    }
}
