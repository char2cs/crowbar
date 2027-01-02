use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, Div, IntoElement as _, ParentElement as _, SharedString, Styled as _,
    Window, div, px,
};
use sidebar::{FileDrop, FolderPhase};
use stage::Page;
use stageview::Rise;
use ui::{
    Extents, PartRole, ReadPart, Readable as _, ScrollArea, Surface, Theme, VirtualRows, text_size,
};

use crate::files_page::FilesPage;
use crate::files_page::carry::carried::Carried;
use crate::files_page::drawing::{Drawing, ROW_TEXT};
use crate::files_page::listed::{Listed, Rows};
use crate::look::line::tall_enough;

const PITCH: f32 = 44.0;
const TEXT: f32 = 15.0;
const PADDING: f32 = 24.0;
const ROOT_WASH: f32 = 0.04;
const NO_MATCH: &str = "No matching files";

impl FilesPage {
    pub(super) fn forget_unstamped(&mut self) {
        self.listed = self.listed.take().filter(|listed| listed.stamp.is_some());
    }

    pub fn scroll_to_top(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.workspace.read(cx).shown_panel().is_none() {
            return Rise::begin(self.scroll.clone(), window, cx);
        }
        self.workspace.update(cx, |workspace, cx| {
            workspace.scroll_to_top(Page::Files, cx);
        });
    }

    pub(super) fn tree(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let rows = self.rows(cx);
        if rows.is_empty() {
            return self.message(window, cx);
        }
        let pitch = f32::from(tall_enough((PITCH, ROW_TEXT), window));
        let extents = Extents::Uniform {
            count: rows.len(),
            pitch,
        };
        let workspace = self.workspace.clone();
        let view = self.workspace.read(cx).folder.file_tree_view();
        let frames = Rc::clone(&self.frames);
        let drawing = Rc::new(Drawing {
            workspace,
            view,
            frames,
            carried: self.carried.as_ref().map(|it| it.path().to_owned()),
            target: self.carried.as_ref().and_then(Carried::target).cloned(),
        });
        let build = move |range: std::ops::Range<usize>, window: &mut Window, cx: &mut App| {
            let shown = rows.get(range).unwrap_or_default();
            let drawn = shown
                .iter()
                .map(|row| drawing.row((row, pitch), window, cx));
            drawn.collect()
        };
        let list = VirtualRows::new(extents, build);
        ScrollArea::new("files", &self.scroll, list).into_any_element()
    }

    pub(super) fn root_wash(
        &self,
        window: &Window,
        cx: &App,
    ) -> Div {
        let target = self.carried.as_ref().and_then(Carried::target);
        if !target.is_some_and(FileDrop::is_root) {
            return div();
        }
        let palette = Theme::of(window, cx).palette(Surface::Ground);
        div().bg(palette.pane_accent().opacity(ROOT_WASH))
    }

    fn rows(
        &mut self,
        cx: &Context<'_, Self>,
    ) -> Rows {
        let folder = Rc::clone(&self.workspace.read(cx).folder);
        let query = self.filter.read(cx).text().to_owned();
        let (stamp, view) = (folder.files_stamp(), folder.file_tree_view());
        let held = self.listed.as_ref();
        let held = held.filter(|it| it.stamp == stamp && it.query == query && it.view == view);
        if let Some(listed) = held {
            return Rc::clone(&listed.rows);
        }
        let rows: Rows = view.listed(folder.files(), &query).into();
        self.listed = Some(Listed {
            stamp,
            query,
            view,
            rows: Rc::clone(&rows),
        });
        rows
    }

    fn message(
        &self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let palette = Theme::of(window, cx).palette(Surface::Ground);
        let folder = &self.workspace.read(cx).folder;
        let is_filtered = !self.filter.read(cx).text().trim().is_empty();
        let said: SharedString = match folder.folder_phase() {
            FolderPhase::NoFolder => "No folder open".into(),
            FolderPhase::Loading => "Loading files…".into(),
            FolderPhase::Unreadable => "This folder cannot be read".into(),
            FolderPhase::Listed if is_filtered => NO_MATCH.into(),
            FolderPhase::Listed => "Folder is empty".into(),
        };
        div()
            .relative()
            .flex()
            .justify_center()
            .p(px(PADDING))
            .text_size(text_size::of(TEXT))
            .text_color(palette.muted_foreground())
            .child(said.clone())
            .readable(ReadPart::new("files message", said, PartRole::Text))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::folder::many_files;
    use crate::test_support::screen::Screen;

    const MANY: usize = 10_000;

    #[gpui::test]
    fn ten_thousand_files_draw_only_what_is_seen_and_scroll_to_the_end(cx: &mut TestAppContext) {
        let mut screen = Screen::with_files(cx, many_files(MANY));
        screen.turn_to_files();
        let first = screen.files();
        assert_eq!(first.first().map(String::as_str), Some("file-00000.rs"));
        assert!(first.len() < 30, "{} rows are drawn", first.len());
        screen.scroll_files(-1_000_000.0);
        let last = screen.files();
        assert_eq!(last.last().map(String::as_str), Some("file-09999.rs"));
        assert!(last.len() < 30, "{} rows are drawn", last.len());
        screen.tap_the_status_bar(Page::Files);
        assert_eq!(screen.files(), first);
    }
}
