mod change_key;
mod change_list;
mod changed_tree_row;
mod merge_card;
mod merge_controls;
mod merge_draft;
mod merge_lines;
mod viewed_box;

pub(crate) use change_list::ChangeList;
pub(crate) use merge_draft::MergeDraft;

use std::rc::Rc;

use gpui::{
    AnyElement, Context, Div, FontWeight, InteractiveElement, IntoElement, ParentElement, Pixels,
    Styled, Window, div, px,
};
use sidebar::{Focus, IndentGuides};
use ui::{Icon, IconName, Palette, ScrollArea, Surface, Theme, radius, shadow};

use crate::panels::changes::changed_tree_row::ChangedTreeRow;
use crate::panels::explorer::{TreeLook, neighbours};
use crate::panels::message::panel_message;
use crate::panels::{Extents, VirtualRows};
use crate::sidebar::{
    ICON_MEDIUM, SPACE_LG, SPACE_MD, SPACE_SM, SPACE_XS, TEXT_BODY, TEXT_CAPTION, TEXT_SMALL,
};
use crate::sidebar::{RowHandler, Sidebar};

const PILL_HEIGHT: Pixels = px(36.0);
const PILL_SHADOW: f32 = 0.1;
const COUNT_INSET: Pixels = px(14.0);
const ROW_INDENT_STEP: f32 = 14.0;

fn branch_pill(
    changes: &ChangeList,
    mono: &'static str,
    palette: &Palette,
) -> Div {
    let parent = changes.parent.clone().map(|parent| {
        div()
            .flex()
            .gap(SPACE_MD)
            .text_color(palette.control_muted_foreground())
            .child("→")
            .child(div().font_family(mono).truncate().child(parent))
    });
    div()
        .mx(SPACE_SM)
        .my(px(2.0))
        .flex()
        .items_center()
        .gap(SPACE_MD)
        .h(PILL_HEIGHT)
        .px(SPACE_MD)
        .rounded(radius::LG)
        .bg(palette.control_surface())
        .text_color(palette.control_foreground())
        .text_size(TEXT_BODY)
        .shadow(shadow::xs(PILL_SHADOW))
        .child(
            Icon::new(IconName::GitBranch)
                .size(ICON_MEDIUM)
                .color(palette.control_muted_foreground()),
        )
        .child(
            div()
                .flex_1()
                .min_w_0()
                .font_family(mono)
                .truncate()
                .child(changes.branch.clone()),
        )
        .children(parent)
}

fn count_line(
    count: usize,
    palette: &Palette,
) -> Div {
    let plural = match count {
        1 => "",
        _ => "s",
    };
    div()
        .px(COUNT_INSET)
        .pt(SPACE_MD)
        .pb(SPACE_XS)
        .text_size(TEXT_CAPTION)
        .text_color(palette.muted_foreground())
        .child(format!("Changed — {count} file{plural}"))
}

const GIT_ERROR: &str = "changes-git-error";
const UNREADABLE: &str = "Git can't read this workspace";

fn git_error(
    reason: String,
    palette: &Palette,
) -> Div {
    div()
        .debug_selector(|| GIT_ERROR.to_owned())
        .mx(SPACE_LG)
        .my(SPACE_MD)
        .flex()
        .flex_col()
        .gap(SPACE_XS)
        .min_w_0()
        .child(
            div()
                .text_size(TEXT_SMALL)
                .font_weight(FontWeight::MEDIUM)
                .text_color(palette.foreground())
                .child(UNREADABLE),
        )
        .child(
            div()
                .text_size(TEXT_CAPTION)
                .text_color(palette.muted_foreground())
                .child(reason),
        )
}

fn changed_line(
    list: &ChangeList,
    at: usize,
    (look, handler): (&TreeLook, &RowHandler),
) -> Option<AnyElement> {
    let row = ChangedTreeRow {
        row: list.rows.get(at)?.clone(),
        neighbours: neighbours(&list.depths, at),
        look: look.clone(),
        handler: Rc::clone(handler),
    };
    let line = div()
        .flex()
        .flex_col()
        .flex_none()
        .w_full()
        .h(px(look.height));
    Some(line.child(row).into_any_element())
}

impl Sidebar {
    fn changed_rows(
        &self,
        list: &Rc<ChangeList>,
        cx: &mut Context<'_, Self>,
    ) -> VirtualRows {
        let handler = Self::row_handler(cx);
        let look = TreeLook {
            indent: ROW_INDENT_STEP,
            guides: IndentGuides::Drawn,
            ..TreeLook::of(&self.data.file_tree_view(), None)
        };
        let extents = Extents::Uniform {
            pitch: look.height,
            count: list.rows.len(),
        };
        let list = Rc::clone(list);
        VirtualRows::new(extents, move |range, _, _| {
            range
                .filter_map(|at| changed_line(&list, at, (&look, &handler)))
                .collect()
        })
    }

    pub(crate) fn changes_panel(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        if self.data.focus() != Focus::Repository {
            return panel_message("No repository open", window, cx);
        }
        let list = self.change_list();
        let mono = Theme::of(window, cx).mono_family();
        let pill = (!list.branch.is_empty()).then(|| branch_pill(&list, mono, palette));
        if let Some(reason) = list.error.clone() {
            let column = div()
                .flex()
                .flex_col()
                .children(pill)
                .child(git_error(reason, palette));
            return column.into_any_element();
        }
        let rows = self.changed_rows(&list, cx);
        let content = div()
            .flex()
            .flex_col()
            .children(pill)
            .children(self.merge_card(window, cx))
            .child(count_line(list.count, palette))
            .child(rows);
        ScrollArea::new("changes-scroll", &self.scrolls.changes, content).into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_changes_panel_renders_the_changed_files(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.data.changes().files.len()),
            1
        );
    }

    #[gpui::test]
    fn a_workspace_git_cannot_read_shows_the_error_instead_of_the_files(cx: &mut TestAppContext) {
        let data = DemoShell::reference().with_git_error("not a git repository");
        let (_, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        assert!(cx.debug_bounds("changes-git-error").is_some(), "the error");
        assert!(cx.debug_bounds("changed-row-src").is_none(), "no tree");
    }

    #[gpui::test]
    fn changed_files_sit_under_folders_that_fold(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        assert!(
            cx.debug_bounds("changed-row-src").is_some(),
            "the folder row"
        );
        assert!(
            cx.debug_bounds("changed-row-src/lib.rs").is_some(),
            "the file row"
        );
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::ToggleChangedFold("src".into()), window, cx);
        });
        cx.run_until_parked();
        assert!(
            cx.debug_bounds("changed-row-src/lib.rs").is_none(),
            "folded away"
        );
    }

    fn open_changes(
        cx: &mut TestAppContext,
        files: usize,
    ) -> (
        std::rc::Rc<crate::test_support::Recorder>,
        gpui::Entity<crate::sidebar::Sidebar>,
        &mut gpui::VisualTestContext,
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_changed_files(files));
        recorder.at_changes_stamp(1);
        recorder.at_revision(1);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        (recorder, sidebar, cx)
    }

    #[gpui::test]
    fn with_fifty_thousand_changed_files_only_the_rows_in_view_are_built(cx: &mut TestAppContext) {
        let (_, _, cx) = open_changes(cx, 50_000);
        let folder = cx.debug_bounds("changed-row-pkg000000").expect("a folder");
        let first = cx
            .debug_bounds("changed-row-pkg000000/file0000000.rs")
            .expect("the first file");
        assert_eq!(first.top() - folder.top(), folder.size.height, "a row each");
        assert!(
            cx.debug_bounds("changed-row-pkg000499/file0049999.rs")
                .is_none(),
            "far below"
        );
        assert!(
            cx.debug_bounds("changed-row-pkg000250").is_none(),
            "a folder far below"
        );
    }

    #[gpui::test]
    fn folding_a_changed_folder_far_down_keeps_the_view(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open_changes(cx, 50_000);
        let pitch = f32::from(
            cx.debug_bounds("changed-row-pkg000000")
                .expect("a folder")
                .size
                .height,
        );
        let down = -(25_250.0 * pitch);
        sidebar.update(cx, |this, cx| {
            this.scrolls.changes.set_offset(point(px(0.0), px(down)));
            cx.notify();
        });
        cx.run_until_parked();
        assert!(cx.debug_bounds("changed-row-pkg000000").is_none(), "far up");
        let folder = cx.debug_bounds("changed-row-pkg000250").expect("in view");
        assert!(
            cx.debug_bounds("changed-row-pkg000250/file0025000.rs")
                .is_some()
        );
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::ToggleChangedFold("pkg000250".into()), window, cx);
        });
        cx.run_until_parked();
        let kept = cx
            .debug_bounds("changed-row-pkg000250")
            .expect("still there");
        assert_eq!(kept.top(), folder.top(), "the view stays");
        assert!(
            cx.debug_bounds("changed-row-pkg000250/file0025000.rs")
                .is_none(),
            "folded away"
        );
        let next = cx.debug_bounds("changed-row-pkg000251").expect("closes up");
        assert_eq!(next.top() - kept.top(), kept.size.height);
    }

    #[gpui::test]
    fn a_redraw_builds_the_changed_rows_only_after_a_change(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open_changes(cx, 300);
        let read = recorder.changes_read();
        assert!(read > 0, "the panel reads the changes");
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert_eq!(recorder.changes_read(), read, "a redraw reads nothing");
        recorder.at_changes_stamp(2);
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert_eq!(recorder.changes_read(), read + 1, "a new stamp");
        recorder.at_revision(7);
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert_eq!(recorder.changes_read(), read + 2, "a new revision");
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::ToggleChangedFold("pkg000000".into()), window, cx);
        });
        cx.run_until_parked();
        assert_eq!(recorder.changes_read(), read + 3, "a fold");
        assert!(cx.debug_bounds("changed-row-pkg000000").is_some());
    }
}
