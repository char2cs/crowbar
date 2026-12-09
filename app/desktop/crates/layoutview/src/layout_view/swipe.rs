mod ide_geometry;
mod ide_ghost;
mod ide_glide;
mod ide_rest;
mod ide_stage;
pub(crate) mod ide_stages;
pub(crate) mod laid_group;
mod swipe_target;

use std::time::Instant;

use gpui::{App, Context};
use layout::{IdeDrawn, PaneGroup, Presentation, Rect, Settled, Tab};
use protocol::PaneId;
use ui::Motion;

use crate::geometry::pane_frame::PaneFrame;
use crate::host::pane_hole::PaneHole;
use crate::layout_view::LayoutView;
use crate::layout_view::swipe::ide_geometry::IdeGeometry;
use crate::layout_view::swipe::laid_group::LaidGroup;
use crate::layoutview::holes_in;

pub use crate::layout_view::swipe::ide_rest::IdeRest;
pub use crate::layout_view::swipe::swipe_target::SwipeTarget;

impl LayoutView {
    pub fn hold_ide(
        &mut self,
        pane: &PaneId,
        drawn: IdeDrawn,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((group, geometry)) = self.ide_of(pane) else {
            return;
        };
        let clock = self.ide_clock(cx);
        if self.ide.hold(&group, (drawn, &geometry), clock) {
            cx.notify();
        }
    }

    pub fn release_ide(
        &mut self,
        pane: &PaneId,
        settled: Settled,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((group, geometry)) = self.ide_of(pane) else {
            return;
        };
        let clock = self.ide_clock(cx);
        let geometry = IdeGeometry {
            stop: settled.form,
            ..geometry
        };
        if self
            .ide
            .release(&group, settled.velocity, (&geometry, clock))
        {
            cx.notify();
        }
    }

    #[must_use]
    pub fn catch_ide(
        &self,
        pane: &PaneId,
    ) -> Option<IdeDrawn> {
        let (group, geometry) = self.ide_of(pane)?;
        Some(self.ide.get(&group)?.drawn(&geometry))
    }

    #[must_use]
    pub fn holes(
        &self,
        content: Rect,
    ) -> Vec<PaneHole> {
        let laying = |group: &PaneGroup, frame: &PaneFrame| self.laid_in(group, frame);
        self.tab.as_ref().map_or_else(Vec::new, |tab| {
            holes_in(tab, (content, self.chrome), (self.source.as_ref(), &laying))
        })
    }

    pub(crate) fn laid(
        &self,
        group: &PaneGroup,
        geometry: &IdeGeometry,
    ) -> LaidGroup {
        let stage = group.top().and_then(|top| Some((top, self.ide.get(top)?)));
        let Some((top, stage)) = stage else {
            return LaidGroup::resting(Presentation::of(group, geometry.area, self.chrome.side));
        };
        let frame = stage.drawn(geometry).frame;
        LaidGroup::moving(group, frame, self.ide.ghost(top))
    }

    pub(crate) fn laid_in(
        &self,
        group: &PaneGroup,
        frame: &PaneFrame,
    ) -> LaidGroup {
        let shown = || Presentation::of(group, frame.local(), self.chrome.side);
        let laid = self.geometry_of(group, frame).map_or_else(
            || LaidGroup::resting(shown()),
            |geometry| self.laid(group, &geometry),
        );
        self.below_title(laid, (group, frame))
    }

    pub(crate) fn geometry_of(
        &self,
        group: &PaneGroup,
        frame: &PaneFrame,
    ) -> Option<IdeGeometry> {
        IdeGeometry::of(group, frame.local(), self.chrome.side)
    }

    pub(crate) fn follow_ide(
        &mut self,
        before: Option<&Tab>,
        cx: &App,
    ) {
        let clock = self.ide_clock(cx);
        let shown = self.ide_groups();
        for (top, geometry) in &shown {
            self.follow_group(before, (top, geometry), clock);
        }
        let kept: Vec<PaneId> = shown.into_iter().map(|(top, _)| top).collect();
        self.ide.retain(&kept);
    }

    fn follow_group(
        &mut self,
        before: Option<&Tab>,
        (top, geometry): (&PaneId, &IdeGeometry),
        clock: (Instant, Motion),
    ) {
        let old = before.and_then(|tab| tab.group_of(top));
        let old = old.filter(|old| old.top() == Some(top));
        let was = old.and_then(|old| old.ide_stop_in(geometry.area, self.chrome.side));
        if let Some(was) = was {
            self.ide.follow(top, (was, geometry), clock);
        }
    }

    pub(crate) fn ide_clock(
        &self,
        cx: &App,
    ) -> (Instant, Motion) {
        (self.clock.now(), Motion::of(cx))
    }

    fn ide_of(
        &self,
        pane: &PaneId,
    ) -> Option<(PaneId, IdeGeometry)> {
        let top = self.tab.as_ref()?.group_of(pane)?.top()?;
        self.ide_groups().into_iter().find(|(held, _)| held == top)
    }

    fn ide_groups(&self) -> Vec<(PaneId, IdeGeometry)> {
        let content = self.local();
        let shown = self.tab.as_ref().filter(|_| content.width > 0.0);
        let leaves = shown.map_or_else(Vec::new, |tab| tab.leaves(content));
        let laid = |(rect, group): (Rect, &PaneGroup)| {
            let frame = PaneFrame::new(rect, content, self.chrome);
            group.top().cloned().zip(self.geometry_of(group, &frame))
        };
        leaves.into_iter().filter_map(laid).collect()
    }
}

#[cfg(test)]
mod tests {
    use std::cell::{Cell, RefCell};
    use std::collections::BTreeSet;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Entity, TestAppContext, VisualTestContext, point, px};
    use layout::{
        Claim, Command, Edge, EditorView, FingerTrail, Guard, IdeStop, IdeSwipe, Layout, SwipePart,
    };
    use ui::Motion;

    use super::*;
    use crate::layout_event::LayoutEvent;
    use crate::test_support::{
        FakeSource, Harness, layout_of, open_tab, open_with, pane_id, settings_layout,
    };

    const FRAME: Duration = Duration::from_millis(16);
    const FRAMES_TO_REST: usize = 60;

    struct Stage<'a> {
        view: Entity<LayoutView>,
        cx: &'a mut VisualTestContext,
        clock: Rc<Cell<Instant>>,
        layout: Layout,
        framed: Rc<RefCell<usize>>,
    }

    fn with_ide(view: EditorView) -> Layout {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        set_view(&mut layout, view);
        layout
    }

    fn set_view(
        layout: &mut Layout,
        view: EditorView,
    ) {
        let command = Command::SetEditorView {
            pane: pane_id("a"),
            view,
        };
        layout.apply(command).expect("a view");
    }

    fn staged(
        cx: &mut TestAppContext,
        layout: Layout,
        source: FakeSource,
    ) -> Stage<'_> {
        let Harness {
            view, cx, clock, ..
        } = open_with(cx, &layout, source);
        let framed = counted(&view, cx);
        Stage {
            view,
            cx,
            clock,
            layout,
            framed,
        }
    }

    fn counted(
        view: &Entity<LayoutView>,
        cx: &mut VisualTestContext,
    ) -> Rc<RefCell<usize>> {
        let framed = Rc::new(RefCell::new(0));
        let count = Rc::clone(&framed);
        let seen = move |_, event: &LayoutEvent, _: &mut App| {
            *count.borrow_mut() += usize::from(*event == LayoutEvent::Framed);
        };
        cx.update(|_, cx| cx.subscribe(view, seen).detach());
        framed
    }

    fn stage(
        cx: &mut TestAppContext,
        view: EditorView,
    ) -> Stage<'_> {
        staged(cx, with_ide(view), FakeSource::starting_at_first_tab())
    }

    impl Stage<'_> {
        fn apply(
            &mut self,
            view: EditorView,
        ) {
            set_view(&mut self.layout, view);
            self.show();
        }

        fn show(&mut self) {
            let tab = self.layout.showing("").cloned();
            self.view.update(self.cx, |view, cx| view.set_tab(tab, cx));
            self.cx.run_until_parked();
        }

        fn after(
            &mut self,
            time: Duration,
        ) {
            self.clock.set(self.clock.get() + time);
            self.cx.update(|window, _| window.refresh());
            self.cx.run_until_parked();
        }

        fn rest(&mut self) {
            (0..FRAMES_TO_REST).for_each(|_| self.after(FRAME));
        }

        fn left_of(
            &mut self,
            part: &'static str,
        ) -> Option<f32> {
            self.cx.debug_bounds(part).map(|at| f32::from(at.left()))
        }

        fn card(&mut self) -> f32 {
            self.left_of("ide-card").expect("a card")
        }

        fn content(&mut self) -> Rect {
            self.view.read_with(self.cx, |view, _| view.local())
        }

        fn hole(
            &mut self,
            name: &str,
        ) -> Option<PaneHole> {
            let content = self.content();
            let holes = self.view.read_with(self.cx, |view, _| view.holes(content));
            holes.into_iter().find(|hole| hole.pane == pane_id(name))
        }

        fn target(
            &mut self,
            (x, y): (f32, f32),
        ) -> Option<SwipeTarget> {
            let at = point(px(x), px(y));
            self.view
                .read_with(self.cx, |view, _| view.swipe_target(at))
        }

        fn rest_of(&mut self) -> IdeRest {
            let rest = self
                .view
                .read_with(self.cx, |view, _| view.ide_rest(&pane_id("a")));
            rest.expect("a chat pane")
        }

        fn swipe(
            &mut self,
            toward: Edge,
            travelled: f32,
        ) -> IdeSwipe {
            let rest = self.rest_of();
            let mut travel = FingerTrail::default();
            travel.advance(travelled, 1.0);
            let claim = Claim {
                axis: toward.axis(),
                toward,
                guard: Guard::Free,
                travel,
                lifted: None,
            };
            IdeSwipe::begin(claim, rest.from, rest.area, rest.share)
        }

        fn hold(
            &mut self,
            swipe: &IdeSwipe,
        ) {
            let drawn = swipe.drawn();
            self.view
                .update(self.cx, |view, cx| view.hold_ide(&pane_id("a"), drawn, cx));
            self.cx.run_until_parked();
        }

        fn release(
            &mut self,
            velocity: f32,
        ) {
            let settled = Settled {
                form: self.rest_of().from,
                edge: Edge::Right,
                velocity,
            };
            let (view, chat) = (self.view.clone(), pane_id("a"));
            view.update(self.cx, |view, cx| view.release_ide(&chat, settled, cx));
            self.cx.run_until_parked();
        }

        fn caught(&mut self) -> Option<IdeDrawn> {
            self.view
                .read_with(self.cx, |view, _| view.catch_ide(&pane_id("a")))
        }
    }

    fn resting_card(cx: &mut TestAppContext) -> f32 {
        stage(cx, EditorView::Open).card()
    }

    #[gpui::test]
    fn opening_slides_the_card_in_from_its_edge(cx: &mut TestAppContext) {
        let rest = resting_card(cx);
        let mut stage = stage(cx, EditorView::Closed);
        assert_eq!(stage.left_of("ide-card"), None, "closed rests bare");
        stage.apply(EditorView::Open);
        let right = f32::from(stage.view.read_with(stage.cx, |v, _| v.bounds.right()));
        let mut last = stage.card();
        assert!(last >= right - 1.0, "from outside the right edge: {last}");
        for _ in 0..4 {
            stage.after(FRAME);
            let next = stage.card();
            assert!(next < last && next > rest, "{next} after {last}");
            last = next;
        }
        stage.rest();
        assert_eq!(stage.card(), rest);
    }

    #[gpui::test]
    fn closing_keeps_drawing_until_the_spring_rests(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Open);
        let rest = stage.card();
        stage.apply(EditorView::Closed);
        assert_eq!(stage.card(), rest, "from where it stood");
        stage.after(FRAME * 4);
        assert!(stage.card() > rest, "on its way out");
        assert!(stage.left_of("pane-part-tab-bar").is_some(), "its tabs");
        assert!(stage.hole("t1").is_some(), "its page stays shown");
        stage.rest();
        assert_eq!(stage.left_of("ide-card"), None);
        assert_eq!(stage.hole("t1"), None);
    }

    #[gpui::test]
    fn reduced_motion_lands_at_once(cx: &mut TestAppContext) {
        let rest = resting_card(cx);
        let mut stage = stage(cx, EditorView::Closed);
        stage.cx.update(|_, cx| cx.set_global(Motion::reduced()));
        stage.apply(EditorView::Open);
        assert_eq!(stage.card(), rest);
        stage.apply(EditorView::Closed);
        assert_eq!(stage.hole("t1"), None);
        assert_eq!(*stage.framed.borrow(), 0, "nothing moved");
    }

    #[gpui::test]
    fn held_frames_move_the_web_holes_with_the_card(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let first = stage.hole("t1").expect("listed from the first frame");
        assert_eq!(first.rect.x, stage.card(), "the page is in the card");
        swipe.advance(200.0, 1.05);
        stage.hold(&swipe);
        let next = stage.hole("t1").expect("a hole");
        assert_eq!(next.rect.x, stage.card());
        assert!(
            (first.rect.x - next.rect.x - 160.0).abs() <= 1.0,
            "{next:?}"
        );
        assert_eq!(next.rect.width, first.rect.width, "no reflow");
        assert!(next.clip.width > first.clip.width, "more of it shows");
        stage.after(Duration::from_secs(1));
        assert_eq!(
            stage.hole("t1"),
            Some(next),
            "nothing runs on its own clock"
        );
    }

    #[gpui::test]
    fn a_frame_is_announced_only_when_a_hole_changed(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        let cases = [(0.0, 1), (0.0, 1), (80.0, 2), (0.0, 2), (-80.0, 3)];
        for (delta, announced) in cases {
            swipe.advance(delta, 1.05);
            stage.hold(&swipe);
            stage.after(FRAME);
            assert_eq!(*stage.framed.borrow(), announced, "after {delta}");
        }
    }

    #[gpui::test]
    fn a_release_glides_from_the_held_frame_and_a_catch_never_jumps(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        swipe.advance(200.0, 1.05);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let held = stage.card();
        stage.release(3.0);
        assert_eq!(stage.card(), held, "the glide starts where the card is");
        stage.after(FRAME * 2);
        let moving = stage.card();
        assert!(moving < held, "{moving}");
        let drawn = stage.caught().expect("a card in flight");
        let again = stage.swipe(Edge::Left, 20.0).catching(drawn);
        stage.hold(&again);
        assert!((stage.card() - moving).abs() <= 1.0, "caught, not moved");
        stage.after(Duration::from_secs(1));
        assert!((stage.card() - moving).abs() <= 1.0, "and held there");
        stage.release(0.0);
        stage.rest();
        assert_eq!(stage.caught(), None, "at rest there is nothing to catch");
    }

    #[gpui::test]
    fn a_card_caught_while_closing_enters_again_from_the_new_edge(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Open);
        stage.apply(EditorView::Closed);
        stage.after(FRAME * 2);
        let closing = stage.card();
        let drawn = stage.caught().expect("a card in flight");
        assert_eq!(drawn.leaving, Some(Edge::Right));
        let swipe = stage.swipe(Edge::Right, 40.0).catching(drawn);
        stage.hold(&swipe);
        assert!(stage.card() < 0.0, "the card comes from the left");
        let ghost = stage.left_of("ide-leaving").expect("the old one");
        assert!((ghost - closing).abs() <= 1.0, "{ghost} from {closing}");
        let chat = stage.hole("a").expect("the chat");
        assert!(chat.clip.x + chat.clip.width <= ghost.ceil(), "{chat:?}");
        stage.after(FRAME * 4);
        assert!(stage.left_of("ide-leaving").expect("still going") > ghost);
        stage.after(FRAME * 12);
        assert_eq!(stage.left_of("ide-leaving"), None, "gone after 180 ms");
    }

    fn sizes_while_moving(
        stage: &mut Stage<'_>,
        view: EditorView,
        name: &str,
    ) -> BTreeSet<(u32, u32)> {
        stage.apply(view);
        let mut sizes = BTreeSet::new();
        for _ in 0..8 {
            let hole = stage.hole(name).expect("a hole");
            sizes.insert((hole.rect.width.to_bits(), hole.rect.height.to_bits()));
            stage.after(FRAME);
        }
        stage.rest();
        sizes
    }

    #[gpui::test]
    fn a_glide_never_resizes_what_keeps_its_size(cx: &mut TestAppContext) {
        let cases = [
            ("a sliding page", EditorView::Closed, EditorView::Open, "t1"),
            ("a covered chat", EditorView::Open, EditorView::Cover, "a"),
            ("a leaving page", EditorView::Open, EditorView::Closed, "t1"),
            (
                "a spreading page",
                EditorView::Open,
                EditorView::Cover,
                "t1",
            ),
            (
                "an unspreading page",
                EditorView::Cover,
                EditorView::Open,
                "t1",
            ),
        ];
        for (name, from, to, pane) in cases {
            let mut stage = stage(cx, from);
            let sizes = sizes_while_moving(&mut stage, to, pane);
            assert_eq!(sizes.len(), 1, "{name}: {sizes:?}");
        }
    }

    #[gpui::test]
    fn a_native_view_in_a_sliding_card_is_laid_out_at_one_size(cx: &mut TestAppContext) {
        let source = FakeSource::starting_at_first_tab().native(pane_id("t1"));
        let mut stage = staged(cx, with_ide(EditorView::Closed), source);
        stage.apply(EditorView::Open);
        let mut sizes = Vec::new();
        for _ in 0..FRAMES_TO_REST {
            let at = stage.cx.debug_bounds("pane-part-t1").expect("an editor");
            sizes.push(at.size);
            stage.after(FRAME);
        }
        sizes.dedup();
        assert_eq!(sizes.len(), 1, "{sizes:?}");
    }

    fn sides(rect: Rect) -> [f32; 4] {
        [rect.x, rect.y, rect.width, rect.height]
    }

    fn apart(
        a: Rect,
        b: Rect,
    ) -> f32 {
        let gaps = sides(a).into_iter().zip(sides(b));
        gaps.map(|(a, b)| (a - b).abs()).fold(0.0, f32::max)
    }

    fn chat_room(stage: &mut Stage<'_>) -> Rect {
        let chat = stage.hole("a").expect("a chat");
        assert!(
            apart(chat.rect, chat.clip) <= 0.5,
            "all of it shows: {chat:?}"
        );
        let drawn = stage.left_of("pane-part-a").expect("drawn");
        assert!((drawn - chat.rect.x).abs() <= 1.5, "{drawn}: {chat:?}");
        chat.rect
    }

    fn rooms_to_rest(stage: &mut Stage<'_>) -> Vec<Rect> {
        (0..FRAMES_TO_REST)
            .map(|_| {
                stage.after(FRAME);
                chat_room(stage)
            })
            .collect()
    }

    fn assert_resizes_into_place(
        rooms: &[Rect],
        case: &str,
    ) {
        let seen: BTreeSet<[u32; 4]> = rooms
            .iter()
            .map(|room| sides(*room).map(f32::to_bits))
            .collect();
        assert!(seen.len() > 4, "{case}: every frame its own: {seen:?}");
        let jumps = rooms.windows(2).rev().take(FRAMES_TO_REST / 4);
        for pair in jumps {
            assert!(apart(pair[0], pair[1]) <= 1.5, "{case}: {pair:?}");
        }
    }

    fn place_ide(
        stage: &mut Stage<'_>,
        (edge, view): (Edge, EditorView),
    ) {
        let place = Command::PlaceIde {
            pane: pane_id("a"),
            edge,
            view,
        };
        stage.layout.apply(place).expect("placed");
        stage.show();
    }

    #[gpui::test]
    fn a_gliding_chat_page_is_its_room_in_every_frame_at_every_dock(cx: &mut TestAppContext) {
        use EditorView::{Closed, Open};
        let edges = [Edge::Left, Edge::Right, Edge::Top, Edge::Bottom];
        let cases = edges.map(|edge| [(edge, Closed, Open), (edge, Open, Closed)]);
        for (edge, from, to) in cases.concat() {
            let mut stage = stage(cx, Closed);
            stage.cx.simulate_resize(gpui::size(px(1600.0), px(1400.0)));
            place_ide(&mut stage, (edge, from));
            stage.rest();
            place_ide(&mut stage, (edge, to));
            let rooms = rooms_to_rest(&mut stage);
            assert_resizes_into_place(&rooms, &format!("{edge:?} {to:?}"));
        }
    }

    #[gpui::test]
    fn a_held_and_a_caught_chat_page_are_their_room_too(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let mut widths = BTreeSet::new();
        for _ in 0..6 {
            swipe.advance(20.0, 1.05);
            stage.hold(&swipe);
            widths.insert(chat_room(&mut stage).width.to_bits());
        }
        assert_eq!(widths.len(), 6, "under the fingers");
        stage.release(3.0);
        stage.after(FRAME * 2);
        let moving = chat_room(&mut stage);
        let drawn = stage.caught().expect("a card in flight");
        let again = stage.swipe(Edge::Left, 20.0).catching(drawn);
        stage.hold(&again);
        assert!(apart(chat_room(&mut stage), moving) <= 1.5, "no jump");
        stage.release(0.0);
        let rooms = rooms_to_rest(&mut stage);
        assert_resizes_into_place(&rooms, "released again");
    }

    #[gpui::test]
    fn a_ringed_chat_page_resizes_into_place(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[("b", "a", Edge::Bottom)]);
        let open = Command::OpenPaneInGroup {
            instance: crate::test_support::editor("t1"),
            onto: pane_id("a"),
            index: None,
        };
        layout.apply(open).expect("a tab");
        set_view(&mut layout, EditorView::Closed);
        let mut stage = staged(cx, layout, FakeSource::starting_at_first_tab());
        stage.apply(EditorView::Open);
        let rooms = rooms_to_rest(&mut stage);
        assert_resizes_into_place(&rooms, "in a split");
    }

    #[gpui::test]
    fn a_pane_beside_the_moving_one_keeps_its_hole(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let open = Command::OpenPaneInGroup {
            instance: crate::test_support::editor("t1"),
            onto: pane_id("a"),
            index: None,
        };
        layout.apply(open).expect("a tab");
        set_view(&mut layout, EditorView::Closed);
        let mut stage = staged(cx, layout, FakeSource::starting_at_first_tab());
        let beside = stage.hole("b").expect("the other pane");
        stage.apply(EditorView::Cover);
        for _ in 0..8 {
            assert_eq!(stage.hole("b").as_ref(), Some(&beside));
            stage.after(FRAME);
        }
    }

    #[gpui::test]
    fn a_point_names_the_part_of_the_shell_under_it(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Open);
        let content = stage.content();
        let chat = stage.hole("a").expect("chat").rect;
        let editor = stage.hole("t1").expect("editor").rect;
        let cases = [
            ((chat.x + 10.0, chat.y + 20.0), SwipePart::Chat, Some("a")),
            (
                (editor.x + 10.0, editor.y + 20.0),
                SwipePart::Content,
                Some("t1"),
            ),
            ((editor.x + 10.0, editor.y - 20.0), SwipePart::TabBar, None),
        ];
        for ((x, y), part, pane) in cases {
            let target = stage.target((x, y)).expect("a target");
            assert_eq!((target.part, target.pane), (part, pane.map(pane_id)));
            assert_eq!(target.group, pane_id("a"));
            let rest = stage.rest_of();
            assert_eq!(rest.from, IdeStop::Dock(Edge::Right));
            assert_eq!(
                (rest.area.width, rest.area.height),
                (content.width, content.height)
            );
        }
        let local = stage
            .target((editor.x + 10.0, editor.y + 20.0))
            .expect("it")
            .local;
        assert_eq!(local, (10.0, 20.0), "from the page's own corner");
        assert_eq!(stage.target((content.width + 5.0, 5.0)), None, "outside");
    }

    #[gpui::test]
    fn a_pane_without_a_chat_takes_no_swipe(cx: &mut TestAppContext) {
        let mut stage = staged(cx, settings_layout(), FakeSource::starting_at_first_tab());
        let tab = stage.layout.showing("").cloned();
        assert!(tab.is_some());
        assert_eq!(stage.target((40.0, 200.0)).map(|target| target.part), None);
    }

    fn drawn_size(
        stage: &mut Stage<'_>,
        part: &'static str,
    ) -> (u32, u32) {
        let size = stage.cx.debug_bounds(part).expect(part).size;
        (
            f32::from(size.width).to_bits(),
            f32::from(size.height).to_bits(),
        )
    }

    fn drawn_sizes(
        stage: &mut Stage<'_>,
        part: &'static str,
    ) -> BTreeSet<(u32, u32)> {
        let frame = |_| {
            let size = drawn_size(stage, part);
            stage.after(FRAME);
            size
        };
        (0..8).map(frame).collect()
    }

    #[gpui::test]
    fn a_native_tab_is_laid_out_once_while_the_card_spreads_and_comes_back(
        cx: &mut TestAppContext
    ) {
        let source = FakeSource::starting_at_first_tab().native(pane_id("t1"));
        let mut stage = staged(cx, with_ide(EditorView::Open), source);
        let docked = drawn_size(&mut stage, "pane-part-t1");
        for view in [EditorView::Cover, EditorView::Open] {
            stage.apply(view);
            let moving = drawn_sizes(&mut stage, "pane-part-t1");
            assert_eq!(moving.len(), 1, "{view:?}: {moving:?}");
            stage.rest();
        }
        assert_eq!(drawn_size(&mut stage, "pane-part-t1"), docked);
    }

    #[gpui::test]
    fn a_held_drag_lays_the_page_out_once(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let mut sizes = BTreeSet::new();
        for _ in 0..10 {
            swipe.advance(20.0, 1.05);
            stage.hold(&swipe);
            let page = stage.hole("t1").expect("a page").rect;
            sizes.insert([page.width, page.height].map(f32::to_bits));
        }
        assert_eq!(sizes.len(), 1, "{sizes:?}");
    }
}
