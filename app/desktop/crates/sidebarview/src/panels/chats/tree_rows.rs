use std::time::Instant;

use gpui::{AnyElement, Context, IntoElement, Window};
use sidebar::{Hold, ProjectId, Row};
use ui::Motion;

use crate::panels::chats::glide_regions::{self, Region};
use crate::panels::chats::kinds::RemovingRow;
use crate::panels::chats::window_lines::Frame;
use crate::panels::{Extents, VirtualRows};
use crate::sidebar::{ROW_PITCH, RowHandler, Sidebar};

pub(crate) fn removing_element(
    (row, hold): (Row, Hold),
    now: Instant,
    handler: RowHandler,
) -> AnyElement {
    RemovingRow {
        row,
        hold,
        now,
        handler,
    }
    .into_any_element()
}

impl Sidebar {
    pub(crate) fn tree_rows(
        &mut self,
        project: &ProjectId,
        width: f32,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Option<AnyElement> {
        let time = (self.clock.now(), Motion::of(cx));
        let tree = &self.tree;
        self.folds
            .retarget(|row| tree.expansion_of_parent(row), time);
        if self.folds.is_moving(time) {
            cx.on_next_frame(window, |_, _, cx| cx.notify());
        }
        let held = self.folds.closing(time.0, time.1);
        let shown = self.shown_rows(project, held)?;
        let mut regions: Vec<Region> = self
            .folds
            .running(time)
            .filter_map(|running| Region::of(&shown, running))
            .collect();
        regions.sort_by_key(|region| region.first);
        let extents = Extents::Uniform {
            pitch: ROW_PITCH,
            count: shown.lines(),
        };
        let trim = glide_regions::trim(&regions);
        let extents = if trim > 0.0 {
            extents.trimmed(trim)
        } else {
            extents
        };
        let frame = Frame {
            shown,
            regions,
            time,
            width,
            current: self.data.current_chat(),
        };
        let build = cx.processor(move |this, range, _, cx| this.window_lines(&frame, range, cx));
        Some(VirtualRows::new(extents, build).into_any_element())
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::collections::HashSet;
    use std::rc::Rc;
    use std::time::Duration;

    use sidebar::{Nesting, RowKind};

    use super::*;
    use crate::panels::Outcome;
    use crate::panels::chats::shown_cache::ShownRows;
    use crate::test_support::prelude::*;

    fn drawn(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> (usize, usize) {
        let shown = shown_now(sidebar, cx);
        (shown.shown.len(), shown.rows().len())
    }

    fn clip_height(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Option<f32> {
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        let clip = cx.debug_bounds("fold-clip");
        clip.map(|bounds| f32::from(bounds.size.height))
    }

    fn rows_below(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        id: &str,
    ) -> u16 {
        sidebar.read_with(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            let rows = this.data.tree(&project).rows;
            let at = rows.iter().position(|row| row.id == RowId::from(id));
            let at = at.expect("the row");
            let below = rows.iter().skip(at + 1);
            let held = below.take_while(|row| row.depth > rows[at].depth);
            u16::try_from(held.count()).expect("a small tree")
        })
    }

    fn foot_top(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> f32 {
        let project = sidebar.read_with(cx, |this, _| this.data.active_project());
        let project = project.expect("a space");
        let selector = format!("foot-new-thread-{}", project.as_str());
        let foot = cx.debug_bounds(selector.leak()).expect("the foot");
        f32::from(foot.top())
    }

    #[gpui::test]
    fn a_folding_subtree_shrinks_inside_one_clip_then_leaves(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        assert_eq!(clip_height(&sidebar, cx), None, "flat at rest");
        let rows = f32::from(rows_below(&sidebar, cx, "demo"));
        let unfolded = foot_top(&sidebar, cx);
        assert!(rows > 0.0, "a subtree to fold");
        sidebar.update(cx, |this, cx| this.toggle_fold(&RowId::from("demo"), cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(90));
        let halfway = clip_height(&sidebar, cx).expect("a clip while moving");
        assert!((halfway - rows * 40.0 * 0.5).abs() < 1.0, "{halfway}");
        time.set(start + Duration::from_millis(180));
        assert_eq!(clip_height(&sidebar, cx), None, "flat again");
        let lost = unfolded - foot_top(&sidebar, cx);
        assert!((lost - rows * 40.0).abs() < 1.0, "a row is 40px: {lost}");
    }

    fn ticking(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> (Rc<Cell<Instant>>, Instant) {
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        (time, start)
    }

    #[gpui::test]
    fn a_draft_opened_under_a_folded_folder_glides_open_with_its_rows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (time, start) = ticking(&sidebar, cx);
        let folder = RowId::from("folder");
        sidebar.update(cx, |this, cx| this.toggle_fold(&folder, cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(180));
        clip_height(&sidebar, cx);
        let (folded, rows) = (
            foot_top(&sidebar, cx),
            f32::from(rows_below(&sidebar, cx, "folder")),
        );
        sidebar.update_in(cx, |this, window, cx| this.start_draft(&folder, window, cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(270));
        let clip = clip_height(&sidebar, cx).expect("a clip while it opens");
        let natural = (rows + 1.0) * 40.0;
        assert!((clip - natural * 0.5).abs() < 1.0, "{clip} of {natural}");
        let halfway = foot_top(&sidebar, cx) - folded;
        assert!(
            (halfway - natural * 0.5).abs() < 1.0,
            "the foot follows: {halfway}"
        );
        time.set(start + Duration::from_millis(360));
        assert_eq!(clip_height(&sidebar, cx), None, "flat again");
        let opened = foot_top(&sidebar, cx) - folded;
        assert!(
            (opened - natural).abs() < 1.0,
            "the draft has its row: {opened}"
        );
    }

    #[gpui::test]
    fn a_fold_toggle_asks_for_its_own_next_frame(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        assert_eq!(clip_height(&sidebar, cx), None, "flat at rest");
        let rows = f32::from(rows_below(&sidebar, cx, "demo"));
        sidebar.update(cx, |this, cx| this.toggle_fold(&RowId::from("demo"), cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(90));
        cx.update(Window::simulate_next_frame);
        cx.run_until_parked();
        let clip = cx.debug_bounds("fold-clip").expect("a clip while moving");
        let halfway = f32::from(clip.size.height);
        assert!((halfway - rows * 40.0 * 0.5).abs() < 1.0, "{halfway}");
    }

    const MANY: usize = 100_000;
    const FAR_OFFSET: f32 = 60_000.0 * 40.0;
    const IN_VIEW: usize = 40;

    fn threads(count: usize) -> Vec<Row> {
        (0..count)
            .map(|n| Row::new(format!("t{n}"), RowKind::Chat, 1, format!("Thread {n}")))
            .collect()
    }

    fn listed_in(
        recorder: &crate::test_support::Recorder,
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        rows: Vec<Row>,
    ) {
        recorder.fill("inv", rows);
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
    }

    fn scroll_to(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        offset: f32,
    ) {
        sidebar.update(cx, |this, cx| {
            let project = this.data.active_project().expect("a space");
            let handle = this.scrolls.of_space(&project);
            handle.set_offset(point(px(0.0), px(-offset)));
            cx.notify();
        });
        cx.run_until_parked();
    }

    fn built_among(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        ids: impl Iterator<Item = String>,
    ) -> Vec<String> {
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.clone());
        ids.filter(|id| bounds.of(&RowId::from(id.as_str())).is_some())
            .collect()
    }

    fn thread_ids() -> impl Iterator<Item = String> {
        (0..MANY).map(|n| format!("t{n}"))
    }

    #[gpui::test]
    fn a_hundred_thousand_threads_build_only_those_in_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        listed_in(&recorder, &sidebar, cx, threads(MANY));
        let top = built_among(&sidebar, cx, thread_ids());
        assert!(top.contains(&"t0".to_owned()), "the first rows are drawn");
        assert!(
            top.len() <= IN_VIEW,
            "only the view is built: {}",
            top.len()
        );
        scroll_to(&sidebar, cx, FAR_OFFSET);
        let far = built_among(&sidebar, cx, thread_ids());
        assert!(
            far.contains(&"t60001".to_owned()),
            "the rows there are built"
        );
        assert!(!far.contains(&"t0".to_owned()), "the first rows are not");
        assert!(far.len() <= IN_VIEW, "{}", far.len());
    }

    fn folded_halfway(
        cx: &mut TestAppContext,
        folder: &str,
        child: &str,
    ) -> (Option<f32>, bool) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let mut rows = vec![nested("repo", RowKind::RepoHeader, 0)];
        rows.extend(folder_of("small", 3));
        rows.extend(folder_of("huge", 100));
        listed_in(&recorder, &sidebar, cx, rows);
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        sidebar.update(cx, |this, cx| this.toggle_fold(&RowId::from(folder), cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(90));
        let clip = clip_height(&sidebar, cx);
        let child = built_among(&sidebar, cx, std::iter::once(child.to_owned()));
        (clip, !child.is_empty())
    }

    fn folder_of(
        name: &str,
        many: usize,
    ) -> Vec<Row> {
        let kids = (0..many).map(|n| Row::new(format!("{name}-{n}"), RowKind::Chat, 2, "Kid"));
        std::iter::once(nested(name, RowKind::Folder, 1))
            .chain(kids)
            .collect()
    }

    fn nested(
        id: &str,
        kind: RowKind,
        depth: u8,
    ) -> Row {
        let mut row = Row::new(id, kind, depth, id);
        row.nesting = Nesting::Parent;
        row
    }

    #[gpui::test]
    fn a_fold_of_a_small_folder_glides_and_a_huge_one_snaps(cx: &mut TestAppContext) {
        let (clip, child) = folded_halfway(cx, "small", "small-0");
        let clip = clip.expect("a small folder glides inside a clip");
        assert!((clip - 3.0 * 40.0 * 0.5).abs() < 1.0, "{clip}");
        assert!(child, "its rows are still drawn halfway");
        let (clip, child) = folded_halfway(cx, "huge", "huge-0");
        assert_eq!(clip, None, "a huge folder holds no clip");
        assert!(!child, "its rows are gone at once");
    }

    #[gpui::test]
    fn a_draft_row_sits_below_its_owner_far_down_the_list(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let mut rows = threads(MANY);
        let owner = nested("far-folder", RowKind::Folder, 1);
        let kids = ["far-a", "far-b"].map(|id| Row::new(id, RowKind::Chat, 2, id));
        rows.splice(60_000..60_000, std::iter::once(owner).chain(kids));
        listed_in(&recorder, &sidebar, cx, rows);
        sidebar.update_in(cx, |this, window, cx| {
            this.start_draft(&RowId::from("far-folder"), window, cx);
        });
        scroll_to(&sidebar, cx, FAR_OFFSET);
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.clone());
        let top = |id: &str| bounds.of(&RowId::from(id)).map(|at| f32::from(at.top()));
        let (last, draft) = (
            top("far-b").expect("the last child"),
            top("draft:far-folder"),
        );
        let draft = draft.expect("the draft row is built where its owner is");
        assert!(draft > last, "below the last child: {draft} vs {last}");
        assert!(top("t0").is_none(), "and the rows above are not built");
    }

    #[gpui::test]
    fn an_inline_rename_survives_scrolling_the_row_out_of_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        listed_in(&recorder, &sidebar, cx, threads(MANY));
        sidebar.update_in(cx, |this, window, cx| {
            this.start_rename(&RowId::from("t3"), window, cx);
        });
        cx.run_until_parked();
        cx.simulate_input("Typed");
        scroll_to(&sidebar, cx, FAR_OFFSET);
        let away = built_among(&sidebar, cx, std::iter::once("t3".to_owned()));
        assert!(away.is_empty(), "the row is out of view");
        let editing = sidebar.read_with(cx, |this, _| this.inline.is_some());
        assert!(editing && recorder.sent().is_empty(), "still being edited");
        scroll_to(&sidebar, cx, 0.0);
        cx.simulate_input("!");
        sidebar.update(cx, |this, cx| this.finish_edit(Outcome::Confirm, cx));
        let renamed = Command::Rename {
            row: RowId::from("t3"),
            name: "Typed!".into(),
        };
        assert_eq!(recorder.sent(), vec![renamed]);
    }

    fn shown_now(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Rc<ShownRows> {
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            this.shown_rows(&project, HashSet::new()).expect("its rows")
        })
    }

    #[gpui::test]
    fn a_redraw_filters_the_tree_only_after_a_shape_change(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let first = shown_now(&sidebar, cx);
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert!(Rc::ptr_eq(&first, &shown_now(&sidebar, cx)), "a redraw");
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&RowId::from("demo")));
        let folded = shown_now(&sidebar, cx);
        assert!(!Rc::ptr_eq(&first, &folded), "a fold");
        assert!(folded.shown.len() < first.shown.len());
        assert!(Rc::ptr_eq(&folded, &shown_now(&sidebar, cx)), "and again");
    }

    #[gpui::test]
    fn every_visible_row_is_drawn(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (shown, listed) = drawn(&sidebar, cx);
        assert!(shown > 0 && shown <= listed);
    }

    #[gpui::test]
    fn a_fork_input_takes_the_final_slot_under_its_parent(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update_in(cx, |this, window, cx| {
            this.start_draft(&RowId::from("folder"), window, cx);
        });
        cx.run_until_parked();
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.clone());
        let tops = ["child", "draft:folder"]
            .map(|id| f32::from(bounds.of(&RowId::from(id)).unwrap_or_default().top()));
        assert!(
            tops[1] > tops[0],
            "the input follows the parent's last child, as develop's: {tops:?}"
        );
    }

    #[gpui::test]
    fn folding_a_parent_draws_fewer_rows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (before, _) = drawn(&sidebar, cx);
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&RowId::from("demo")));
        assert!(drawn(&sidebar, cx).0 < before);
    }
}
