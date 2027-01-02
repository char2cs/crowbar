use std::time::Instant;

use gpui::{AnyElement, App, Context, IntoElement, Window, px};
use sidebar::{ProjectId, RowId};
use ui::{Motion, Theme};

use crate::panels::chats::tree::Moves;
use crate::panels::chats::tree::reveal::bring_into_view;
use crate::panels::chats::visible::region::{self, Region};
use crate::panels::chats::visible::{Closing, Frame, ShownRows};
use crate::panels::{Extents, ReasonFit, ReasonLines, VirtualRows};
use crate::sidebar::{Sidebar, reason_height, row_pitch};

fn trimmed(
    extents: Extents,
    by: f32,
) -> Extents {
    if by <= 0.0 {
        return extents;
    }
    extents.trimmed(by)
}

impl Sidebar {
    pub(crate) fn tree_rows(
        &mut self,
        project: &ProjectId,
        width: f32,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Option<AnyElement> {
        let time = (self.clock.now(), Motion::of(cx));
        let moves = self.moves(project, time, (window, cx))?;
        let wanted = self.take_revealed(project, time, cx);
        let closing = Closing {
            folds: self.lists.folds.closing(time.0, time.1),
            rows: moves.closing(),
        };
        let shown = self.shown_rows(project, closing)?;
        let frame = Frame {
            regions: self.regions(&shown, time),
            shown,
            moves,
            time,
            width,
            current: self.data.current_chat(),
        };
        let extents = self.extents_of(&frame, cx);
        let line = wanted.and_then(|id| line_of(&frame.shown, &id));
        let into = line.map(|line| extents.top_of(line));
        let build = cx.processor(move |this, range, _, cx| this.window_lines(&frame, range, cx));
        let rows = VirtualRows::new(extents, build);
        let Some(into) = into else {
            return Some(rows.into_any_element());
        };
        let pitch = row_pitch(Theme::app(cx).ui_scale());
        Some(
            self.revealing(rows, project, (into, pitch))
                .into_any_element(),
        )
    }

    fn moves(
        &mut self,
        project: &ProjectId,
        time: (Instant, Motion),
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Option<Moves> {
        let listed = self.listed();
        let (tree, lists) = (&self.tree, &mut self.lists);
        let expansion = |row: &RowId| tree.expansion_of_parent(row);
        lists.folds.retarget(expansion, time);
        let moves = lists.shifts.follow((&listed, tree), project, time)?;
        if lists.folds.is_moving(time) || !moves.is_empty() {
            cx.on_next_frame(window, |_, _, cx| cx.notify());
        }
        Some(moves)
    }

    fn extents_of(
        &self,
        frame: &Frame,
        cx: &App,
    ) -> Extents {
        let extents = line_extents(frame, &mut self.lists.reasons.borrow_mut(), cx);
        let pitch = row_pitch(Theme::app(cx).ui_scale());
        trimmed(extents, region::trim(&frame.regions, pitch))
    }

    fn regions(
        &self,
        shown: &ShownRows,
        time: (Instant, Motion),
    ) -> Vec<Region> {
        let running = self.lists.folds.running(time);
        let mut regions: Vec<Region> = running
            .filter_map(|running| Region::of(shown, running))
            .collect();
        regions.sort_by_key(|region| region.first);
        regions
    }

    fn revealing(
        &mut self,
        rows: VirtualRows,
        project: &ProjectId,
        (into, pitch): (f32, f32),
    ) -> VirtualRows {
        let handle = self.scrolls.of_space(project);
        let into = px(into);
        rows.on_placed(move |top, view, window, cx| {
            let moved = bring_into_view(&handle, (top + into, view), pitch);
            moved.then(|| draw_again(window, cx));
        })
    }
}

fn line_extents(
    frame: &Frame,
    reasons: &mut ReasonLines,
    cx: &App,
) -> Extents {
    let Frame {
        shown,
        moves,
        width,
        ..
    } = frame;
    let fit = ReasonFit::of(*width, cx);
    let pitch = row_pitch(fit.ui_scale);
    let count = shown.lines();
    let has_reasons = shown.rows().iter().any(|row| row.operation.is_some());
    if !has_reasons && moves.is_empty() {
        return Extents::Uniform { pitch, count };
    }
    let after = (0..count).scan(0.0, |top, line| {
        let index = shown.shown.index(line);
        let row = index.and_then(|index| shown.rows().get(index));
        let lines = row.map_or(0, |row| reasons.in_tree(row, fit, cx));
        let share = row.map_or(1.0, |row| moves.share_of(&row.id));
        *top += (pitch + reason_height(lines, fit.ui_scale)) * share;
        Some(*top)
    });
    Extents::Stacked(std::iter::once(0.0).chain(after).collect::<Vec<_>>().into())
}

fn draw_again(
    window: &Window,
    cx: &mut App,
) {
    let drawn = window.current_view();
    cx.defer(move |cx| cx.notify(drawn));
}

fn line_of(
    shown: &ShownRows,
    id: &RowId,
) -> Option<usize> {
    let at = shown.rows().iter().position(|row| &row.id == id)?;
    shown.shown.position(at)
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use sidebar::{Nesting, Operation, OperationId, OperationPhase, Row, RowKind, SpaceOperation};

    use super::*;
    use crate::panels::Outcome;
    use crate::panels::chats::row_elements::RowVerb;
    use crate::sidebar::INDENT_STEP;
    use crate::test_support::prelude::*;
    use slotview::Hover;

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

    const LISTED: [&str; 5] = ["lead", "sub", "nested", "leaf", "after"];

    fn a_thread_over_git_threads() -> Vec<Row> {
        vec![
            Row::new("lead", RowKind::Chat, 1, "Lead"),
            Row::new("sub", RowKind::Chat, 2, "Sub"),
            git_thread("nested", 2),
            git_thread("leaf", 3),
            Row::new("after", RowKind::Chat, 1, "After"),
        ]
    }

    type Corner = Option<(f32, f32)>;

    fn corners(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> [Corner; 5] {
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.clone());
        LISTED.map(|id| {
            let bounds = bounds.of(&RowId::from(id))?;
            Some((bounds.left().into(), bounds.top().into()))
        })
    }

    fn stopped_clock(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Rc<Cell<Instant>> {
        let time = Rc::new(Cell::new(Instant::now()));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        time
    }

    fn remove_lead(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) {
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::RequestRemoval("lead".into()), window, cx);
        });
    }

    type BringBack = fn(&mut Sidebar, &mut Window, &mut Context<'_, Sidebar>);

    const BROUGHT_BACK: [BringBack; 2] = [
        |this, window, cx| this.apply(Intent::Keep("lead".into()), window, cx),
        |this, _, cx| this.removal_refused(&"lead".into(), "busy".into(), cx),
    ];

    #[gpui::test]
    fn rows_that_outlive_a_removal_glide_to_their_new_place_and_back(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let time = stopped_clock(&sidebar, cx);
        let pass = |millis| time.set(time.get() + Duration::from_millis(millis));
        listed_in(&recorder, &sidebar, cx, a_thread_over_git_threads());
        let before = corners(&sidebar, cx);
        let [Some(_), Some(sub), Some(nested), Some(leaf), Some(after)] = before else {
            panic!("every row is drawn: {before:?}");
        };
        for bring_back in BROUGHT_BACK {
            remove_lead(&sidebar, cx);
            assert_eq!(corners(&sidebar, cx)[1..], before[1..], "no jump");
            pass(90);
            let [_, closing, moving, ..] = corners(&sidebar, cx);
            assert_eq!(closing, Some(sub), "the plain thread closes where it was");
            let halfway = (nested.0 - 0.5 * INDENT_STEP, nested.1 - 20.0);
            assert_eq!(moving, Some(halfway));
            pass(90);
            let settled = [
                None,
                Some((nested.0 - INDENT_STEP, nested.1 - 40.0)),
                Some((leaf.0 - INDENT_STEP, leaf.1 - 40.0)),
                Some((after.0, after.1 - 40.0)),
            ];
            assert_eq!(corners(&sidebar, cx)[1..], settled, "one level up");
            sidebar.update_in(cx, bring_back);
            let back = corners(&sidebar, cx);
            assert_eq!(back[2..], settled[1..], "no jump back");
            pass(180);
            assert_eq!(corners(&sidebar, cx), before, "exactly as it was");
        }
    }

    #[gpui::test]
    fn the_daemons_answer_moves_no_row_that_has_already_settled(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let time = stopped_clock(&sidebar, cx);
        listed_in(&recorder, &sidebar, cx, a_thread_over_git_threads());
        remove_lead(&sidebar, cx);
        corners(&sidebar, cx);
        time.set(time.get() + Duration::from_millis(180));
        let settled = corners(&sidebar, cx);
        let left = vec![
            git_thread("nested", 1),
            git_thread("leaf", 2),
            Row::new("after", RowKind::Chat, 1, "After"),
        ];
        listed_in(&recorder, &sidebar, cx, left);
        let answered = corners(&sidebar, cx);
        for at in 2..LISTED.len() {
            let wanted = settled[at].map(|(left, top)| (left, top - 40.0));
            assert_eq!(answered[at], wanted, "{}", LISTED[at]);
        }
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

    fn made(
        recorder: &crate::test_support::Recorder,
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        rows: Vec<Row>,
    ) {
        recorder.make_current("new");
        sidebar.update(cx, |this, cx| this.reveal_row(&RowId::from("new"), cx));
        listed_in(recorder, sidebar, cx, rows);
    }

    fn met_at_start(
        recorder: &crate::test_support::Recorder,
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) {
        listed_in(recorder, sidebar, cx, threads(100));
        scroll_to(sidebar, cx, 0.0);
    }

    fn with_new(at: usize) -> Vec<Row> {
        let mut rows = threads(100);
        rows.insert(at, Row::new("new", RowKind::Chat, 1, "New"));
        rows
    }

    fn in_view(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        id: &str,
    ) -> bool {
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("a space");
            let view = this.scrolls.of_space(&project).bounds();
            let row = this.row_bounds.of(&RowId::from(id));
            row.is_some_and(|row| row.top() >= view.top() && row.bottom() <= view.bottom())
        })
    }

    fn drawn(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        id: &str,
    ) -> bool {
        !built_among(sidebar, cx, std::iter::once(id.to_owned())).is_empty()
    }

    #[gpui::test]
    fn a_thread_made_below_the_view_is_scrolled_into_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        made(&recorder, &sidebar, cx, with_new(100));
        assert!(drawn(&sidebar, cx, "new"), "the row just made is in view");
        assert!(
            drawn(&sidebar, cx, "t99"),
            "it sits at the foot of the view"
        );
    }

    #[gpui::test]
    fn a_thread_made_below_a_view_with_a_line_above_the_list_ends_in_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        let project = sidebar.read_with(cx, |this, _| this.data.active_project());
        let project = project.expect("an active space");
        let failed = OperationPhase::Failed {
            reason: "no".into(),
        };
        recorder.operation(
            project.as_str(),
            SpaceOperation::new(OperationId::from("op"), "Import".into(), failed),
        );
        made(&recorder, &sidebar, cx, with_new(100));
        assert!(in_view(&sidebar, cx, "new"), "the whole row is in view");
    }

    #[gpui::test]
    fn a_thread_made_above_the_view_is_scrolled_into_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        scroll_to(&sidebar, cx, 2000.0);
        made(&recorder, &sidebar, cx, with_new(0));
        assert!(drawn(&sidebar, cx, "new"), "the row just made is in view");
    }

    #[gpui::test]
    fn choosing_a_thread_that_was_already_listed_leaves_the_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        recorder.make_current("t90");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert!(drawn(&sidebar, cx, "t0"), "the view has not moved");
        assert!(!drawn(&sidebar, cx, "t90"), "an old row is not chased");
    }

    #[gpui::test]
    fn a_new_thread_is_followed_once_and_the_view_is_then_left(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        made(&recorder, &sidebar, cx, with_new(100));
        scroll_to(&sidebar, cx, 0.0);
        assert!(!drawn(&sidebar, cx, "new"), "the user's scroll holds");
    }

    #[gpui::test]
    fn a_folder_made_below_the_view_is_scrolled_into_it_to_be_named(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        listed_in(&recorder, &sidebar, cx, with_new(100));
        sidebar.update_in(cx, |this, window, cx| {
            this.name_new_row((RowId::from("new"), "New folder"), window, cx);
        });
        cx.run_until_parked();
        assert!(drawn(&sidebar, cx, "t99"), "the view is at the foot");
        assert!(!drawn(&sidebar, cx, "t0"), "it moved to the new row");
    }

    #[gpui::test]
    fn a_thread_made_in_a_folded_folder_unfolds_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        listed_in(
            &recorder,
            &sidebar,
            cx,
            vec![nested("box", RowKind::Folder, 0)],
        );
        sidebar.update(cx, |this, cx| {
            this.toggle_fold(&RowId::from("box"), cx);
        });
        cx.run_until_parked();
        let filled = vec![
            nested("box", RowKind::Folder, 0),
            Row::new("new", RowKind::Chat, 1, "New"),
        ];
        made(&recorder, &sidebar, cx, filled);
        assert!(drawn(&sidebar, cx, "new"), "the row just made is in view");
    }

    #[gpui::test]
    fn a_thread_made_elsewhere_is_left_alone_when_first_selected(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        met_at_start(&recorder, &sidebar, cx);
        listed_in(&recorder, &sidebar, cx, with_new(100));
        recorder.make_current("new");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert!(drawn(&sidebar, cx, "t0"), "the view has not moved");
        assert!(!drawn(&sidebar, cx, "new"));
    }

    #[gpui::test]
    fn a_thread_made_far_down_in_a_folded_folder_ends_in_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let mut rows = threads(100);
        rows.push(nested("box", RowKind::Folder, 1));
        rows.extend((0..20).map(|n| Row::new(format!("k{n}"), RowKind::Chat, 2, "Kid")));
        listed_in(&recorder, &sidebar, cx, rows.clone());
        scroll_to(&sidebar, cx, 100.0 * 40.0);
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, cx| {
            this.clock = Rc::new(move || read.get());
            this.toggle_fold(&RowId::from("box"), cx);
        });
        cx.run_until_parked();
        time.set(start + Duration::from_secs(1));
        cx.update(Window::simulate_next_frame);
        cx.run_until_parked();
        rows.push(Row::new("new", RowKind::Chat, 2, "New"));
        made(&recorder, &sidebar, cx, rows);
        time.set(start + Duration::from_secs(2));
        cx.update(Window::simulate_next_frame);
        cx.run_until_parked();
        assert!(in_view(&sidebar, cx, "new"), "the row just made is in view");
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
        let mut rows = vec![nested("repo", RowKind::Folder, 0)];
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

    fn telling() -> Row {
        let mut row = Row::new("next", RowKind::Chat, 0, "Next");
        row.operation = Some(Operation {
            label: "New thread".into(),
            phase: OperationPhase::Running,
            id: None,
            detail: Some("cloning".into()),
            dismissible: true,
        });
        row
    }

    fn failed() -> Row {
        let mut row = Row::new("first", RowKind::Folder, 0, "First");
        let reason = "no".into();
        row.operation = Some(Operation {
            label: "First".into(),
            phase: OperationPhase::Failed { reason },
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    fn failed_quietly() -> Row {
        let mut row = failed();
        row.owned_root = true;
        row
    }

    fn next_top(
        cx: &mut TestAppContext,
        first: Row,
        font: f32,
    ) -> f32 {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| Theme::default().with_ui_font_size(font).install(cx));
        cx.update(|window, cx| window.set_rem_size(Theme::app(cx).rem_size()));
        listed_in(&recorder, &sidebar, cx, vec![first, telling()]);
        let detail = cx.debug_bounds("operation-detail").expect("the next row");
        f32::from(detail.top())
    }

    #[gpui::test]
    fn a_failed_repository_keeps_its_row_and_says_why_under_its_name(cx: &mut TestAppContext) {
        let mut repo = failed_quietly();
        repo.owner = Some("git".into());
        assert_eq!(repo.shown_label(), "First");
        assert_eq!(
            RowVerb::hover_items(&repo),
            vec![Hover::Core(RowVerb::RepoMenu)],
            "no x and no thread"
        );
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        listed_in(&recorder, &sidebar, cx, vec![repo, telling()]);
        let next = cx.debug_bounds("operation-detail").expect("the next row");
        let reason = cx.debug_bounds("operation-reason").expect("the reason");
        assert!(cx.debug_bounds("operation-dismiss").is_none());
        assert!(reason.bottom() <= next.top(), "{reason:?} {next:?}");
    }

    #[gpui::test]
    fn the_room_for_a_reason_follows_the_ui_font_size(cx: &mut TestAppContext) {
        let told = next_top(cx, failed(), 24.0);
        let plain = next_top(cx, Row::new("first", RowKind::Folder, 0, "First"), 24.0);
        let scale = Theme::default().with_ui_font_size(24.0).ui_scale();
        let expected = reason_height(1, scale);
        assert_eq!((told - plain).round(), expected.round());
    }

    const LONG: &str = "Crowbar couldn't find the claude program. Install it and make sure it's on your PATH, then try again.";

    fn told_at_length() -> Row {
        let mut row = failed();
        if let Some(operation) = row.operation.as_mut() {
            let reason = LONG.into();
            operation.phase = OperationPhase::Failed { reason };
        }
        row
    }

    #[gpui::test]
    fn the_row_below_starts_right_after_a_long_reason(cx: &mut TestAppContext) {
        for font in [15.0, 24.0] {
            let plain = Row::new("first", RowKind::Folder, 0, "First");
            let plain = next_top(&mut *cx, plain, font);
            let (recorder, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            cx.update(|_, cx| Theme::default().with_ui_font_size(font).install(cx));
            cx.update(|window, cx| window.set_rem_size(Theme::app(cx).rem_size()));
            listed_in(&recorder, &sidebar, cx, vec![told_at_length(), telling()]);
            let next = cx.debug_bounds("operation-detail").expect("the next row");
            let reason = cx.debug_bounds("operation-reason").expect("the reason");
            let room = f32::from(next.top()) - plain;
            assert_eq!(
                room.round(),
                f32::from(reason.size.height).round(),
                "{font}"
            );
        }
    }
}
