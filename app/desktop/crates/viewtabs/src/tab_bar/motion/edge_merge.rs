use std::time::Instant;

use gpui::App;
use layout::TabId;
use ui::Motion;

use crate::gesture::{DragSession, Stance};
use crate::strip::span::Span;
use crate::strip::strip_metrics::{BODY_INSET, as_float, body_width, slot_width};
use crate::tab::{FLARE, ShellLook, TabView, joins_pane};
use crate::tab_bar::motion::easing::merge_ease::MergeEase;
use crate::tab_bar::slots::standing::Standing;
use crate::tab_bar::{TabBar, position};

impl TabBar {
    #[must_use]
    pub fn edge_merge(
        &self,
        cx: &App,
    ) -> (f32, f32) {
        self.merged(((self.clock)(), Motion::of(cx)))
    }

    pub(crate) fn merged(
        &self,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        self.merge
            .map_or((0.0, 0.0), |ease| ease.shown(self.touching(at), at))
    }

    pub(crate) fn merge_of(
        &self,
        tab: TabId,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        if self.active != Some(tab) || self.joined().is_none() {
            return (0.0, 0.0);
        }
        let (left, right) = self.merged(at);
        let (near_left, near_right) = self.touching(at);
        let touched = |near: f32| f32::from(u8::from(near > 0.0));
        (left * touched(near_left), right * touched(near_right))
    }

    pub(crate) fn follow_merge(
        &mut self,
        at: (Instant, Motion),
    ) {
        if self.row.size.width <= gpui::px(0.0) || self.tabs.is_empty() {
            self.merge = None;
            return;
        }
        let seen = (self.standing(), self.touching(at));
        self.merge
            .get_or_insert_with(|| MergeEase::resting(seen.0, seen.1))
            .follow(seen, at);
    }

    fn joined(&self) -> Option<(usize, &TabView)> {
        let index = position(&self.tabs, self.active?)?;
        let tab = self.tabs.get(index)?;
        let joins = self.look_of(index) == ShellLook::Active && joins_pane(tab.members.len());
        joins.then_some((index, tab))
    }

    fn standing(&self) -> Standing {
        let joined = self.joined();
        Standing {
            tab: joined.map(|(_, tab)| tab.id),
            index: joined.map_or(0, |(index, _)| index),
            tabs: self.tabs.len(),
            sidebar: self.sidebar,
            stance: joined
                .and_then(|(_, tab)| self.holding(tab.id))
                .map_or(Stance::Seated, DragSession::stance),
        }
    }

    fn touching(
        &self,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        let Some((index, tab)) = self.joined() else {
            return (0.0, 0.0);
        };
        let held = self.holding(tab.id).filter(|drag| !drag.out);
        let body = held.map_or_else(
            || self.seated_body((index, tab.id), at),
            |drag| self.held_body(drag).0,
        );
        let width = f32::from(self.row.size.width);
        (
            reach(body.x, body.end()),
            reach(width - body.end(), width - body.x),
        )
    }

    fn seated_body(
        &self,
        (index, tab): (usize, TabId),
        at: (Instant, Motion),
    ) -> Span {
        let strip = f32::from(self.strip_left() - self.row.origin.x);
        let slot = slot_width(self.tabs.len(), self.strip_width());
        let moved = f32::from(self.scroll.offset().x) + self.shift(index, tab, at);
        let left = strip + as_float(index) * slot + moved + BODY_INSET;
        let x = left.max(strip + BODY_INSET);
        let end = (left + body_width(slot)).min(strip + self.strip_width() - BODY_INSET);
        Span { x, width: end - x }
    }
}

fn reach(
    near: f32,
    far: f32,
) -> f32 {
    if far <= FLARE {
        return 0.0;
    }
    1.0 - (near.max(0.0) / FLARE).min(1.0)
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{
        App, Context, Entity, Modifiers, MouseButton, Pixels, Point, ScrollDelta, ScrollEvent,
        TestAppContext, VisualTestContext, Window, point, px, size,
    };
    use layout::{Command, TabId};
    use ui::Motion;

    use crate::strip::event::Event;
    use crate::strip::strip_metrics::LIGHTS_PADDING;
    use crate::tab_bar::slots::sidebar_state::SidebarState;
    use crate::tab_bar::{TabBar, position};
    use crate::test_support::{open, view};

    fn stands(
        cx: &mut VisualTestContext,
        slot: &'static str,
    ) -> (f32, f32) {
        let slot = cx.debug_bounds(slot).expect(slot);
        let width = cx.update(|window, _| window.viewport_size().width);
        let (left, right) = (slot.left() + px(3.0), slot.right() - px(3.0));
        (left.into(), (width - right).into())
    }

    fn opened(
        cx: &mut TestAppContext,
        (state, active): (SidebarState, u64),
    ) -> (Entity<TabBar>, &mut VisualTestContext) {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        let harness = open(cx, tabs, active);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        cx.simulate_resize(size(px(900.0), px(400.0)));
        bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
        cx.run_until_parked();
        (bar, cx)
    }

    #[gpui::test]
    fn the_first_tab_stands_flush_with_a_left_pane_edge_with_no_margin_before_the_tabs(
        cx: &mut TestAppContext
    ) {
        let (bar, cx) = opened(cx, (SidebarState::Open, 1));
        assert_eq!(stands(cx, "tab-slot-0").0, 0.0);
        assert_eq!(bar.read_with(cx, TabBar::edge_merge), (1.0, 0.0));
    }

    const ROOMY: f32 = 900.0;
    const TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP: f32 = LIGHTS_PADDING + 477.0;

    #[gpui::test]
    fn with_the_sidebar_on_the_right_the_tabs_still_start_at_the_left(cx: &mut TestAppContext) {
        let (bar, cx) = opened(cx, (SidebarState::OpenRight, 1));
        assert_eq!(stands(cx, "tab-slot-0").0, LIGHTS_PADDING + 3.0);
        assert_eq!(bar.read_with(cx, TabBar::edge_merge), (0.0, 0.0));
    }

    #[gpui::test]
    fn the_active_tab_merges_only_with_an_edge_it_really_touches(cx: &mut TestAppContext) {
        let full = TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP;
        let cases = [
            ((SidebarState::OpenRight, 2), full, (0.0, 1.0)),
            ((SidebarState::OpenRight, 1), full, (0.0, 0.0)),
            ((SidebarState::OpenRight, 2), ROOMY, (0.0, 0.0)),
            ((SidebarState::Open, 2), ROOMY, (0.0, 0.0)),
            ((SidebarState::Open, 2), 491.0, (0.0, 0.0)),
            ((SidebarState::ClosedLeft, 1), ROOMY, (0.0, 0.0)),
            ((SidebarState::ClosedRight, 2), ROOMY, (0.0, 0.0)),
        ];
        for (case, width, merged) in cases {
            let (bar, cx) = opened(cx, case);
            cx.simulate_resize(size(px(width), px(400.0)));
            assert_eq!(merge_of(&bar, cx), merged, "{case:?} at {width}");
        }
    }

    #[gpui::test]
    fn a_last_tab_that_reaches_the_right_edge_stands_flush_with_it(cx: &mut TestAppContext) {
        let (bar, cx) = opened(cx, (SidebarState::OpenRight, 2));
        let width = px(TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP);
        cx.simulate_resize(size(width, px(400.0)));
        assert_eq!(merge_of(&bar, cx), (0.0, 1.0));
        assert_eq!(stands(cx, "tab-slot-1").1, 0.0, "exactly flush");
    }

    #[gpui::test]
    fn a_tab_scrolled_out_past_the_end_of_the_strip_touches_no_edge(cx: &mut TestAppContext) {
        let cases = [
            (SidebarState::ClosedLeft, 1, -LIGHTS_PADDING - 30.0),
            (SidebarState::Open, 12, -700.0),
        ];
        for (state, active, offset) in cases {
            let tabs: Vec<_> = (1..=12).map(|id| view(id, &["a"])).collect();
            let harness = open(cx, tabs, active);
            let (bar, cx) = (harness.bar, harness.cx);
            cx.update(|_, cx| cx.set_global(Motion::reduced()));
            cx.simulate_resize(size(px(600.0), px(400.0)));
            bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
            cx.run_until_parked();
            scroll_to(&bar, offset, cx);
            assert_eq!(merge_of(&bar, cx), (0.0, 0.0), "{state:?}");
        }
    }

    fn scroll_to(
        bar: &Entity<TabBar>,
        offset: f32,
        cx: &mut VisualTestContext,
    ) {
        bar.update(cx, |bar, cx| {
            bar.scroll.set_offset(point(px(offset), px(0.0)));
            cx.notify();
        });
    }

    fn merge_of(
        bar: &Entity<TabBar>,
        cx: &mut VisualTestContext,
    ) -> (f32, f32) {
        cx.run_until_parked();
        bar.read_with(cx, TabBar::edge_merge)
    }

    #[gpui::test]
    fn a_split_tab_has_no_joined_shape_so_it_merges_nothing(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a", "b"])], 1);
        assert_eq!(merge_of(&harness.bar, harness.cx), (0.0, 0.0));
    }

    #[gpui::test]
    fn overflowing_tabs_merge_only_while_the_first_still_covers_the_edge(cx: &mut TestAppContext) {
        let tabs: Vec<_> = (1..=12).map(|id| view(id, &["a"])).collect();
        let harness = open(cx, tabs.clone(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        cx.simulate_resize(size(px(600.0), px(400.0)));
        let off_the_strip = point(px(300.0), px(200.0));
        cx.simulate_mouse_move(off_the_strip, None, Modifiers::none());
        assert_eq!(merge_of(&bar, cx), (1.0, 0.0), "at rest");
        scroll_to(&bar, -300.0, cx);
        assert_eq!(merge_of(&bar, cx), (0.0, 0.0), "scrolled away");
        let last = Some(TabId(12));
        bar.update(cx, |bar, cx| bar.set_tabs(tabs.clone(), last, cx));
        assert_eq!(merge_of(&bar, cx), (0.0, 0.0), "the last tab");
        let first = Some(TabId(1));
        bar.update(cx, |bar, cx| bar.set_tabs(tabs, first, cx));
        assert_eq!(merge_of(&bar, cx), (1.0, 0.0), "revealed again");
        assert_eq!(stands(cx, "tab-slot-0").0, 0.0, "exactly flush");
    }

    #[gpui::test]
    fn a_tab_held_over_for_a_merge_is_a_box_so_the_pane_keeps_its_corner(cx: &mut TestAppContext) {
        let (bar, cx) = opened(cx, (SidebarState::Open, 1));
        let middle = cx.debug_bounds("tab-slot-0").expect("slot").center();
        bar.update(cx, |bar, cx| bar.hover_at((middle, None), cx));
        assert_eq!(merge_of(&bar, cx), (0.0, 0.0), "a merge target");
        let off_the_strip = point(px(300.0), px(200.0));
        bar.update(cx, |bar, cx| bar.hover_at((off_the_strip, None), cx));
        assert_eq!(merge_of(&bar, cx), (1.0, 0.0), "joined again");
    }

    #[gpui::test]
    fn the_merge_eases_in_and_out_as_the_active_tab_changes(cx: &mut TestAppContext) {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        let harness = open(cx, tabs.clone(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let now = Rc::new(Cell::new(Instant::now()));
        let reading = Rc::clone(&now);
        bar.update(cx, |bar, _| bar.clock = Rc::new(move || reading.get()));
        assert_eq!(merge_of(&bar, cx), (1.0, 0.0), "at rest from the start");
        let second = Some(TabId(2));
        bar.update(cx, |bar, cx| bar.set_tabs(tabs, second, cx));
        let seen = [0, 40, 400].map(|step| {
            now.set(now.get() + Duration::from_millis(step));
            merge_of(&bar, cx).0
        });
        assert_eq!((seen[0], seen[2]), (1.0, 0.0), "{seen:?}");
        assert!(0.0 < seen[1] && seen[1] < 1.0, "on its way: {seen:?}");
    }

    mod drag {
        use super::*;

        struct Rig<'a> {
            bar: Entity<TabBar>,
            cx: &'a mut VisualTestContext,
            now: Rc<Cell<Instant>>,
        }

        fn reorder(
            bar: &mut TabBar,
            (tab, to): (TabId, usize),
            cx: &mut Context<'_, TabBar>,
        ) {
            let mut tabs = bar.tabs.clone();
            let from = position(&tabs, tab).expect("the moved tab");
            let moved = tabs.remove(from);
            tabs.insert(to, moved);
            bar.set_tabs(tabs, bar.active, cx);
        }

        fn moved_by(event: &Event) -> Option<(TabId, usize)> {
            let Event::Apply(commands) = event else {
                return None;
            };
            let [Command::MoveTab { tab, to_index }] = commands.as_slice() else {
                return None;
            };
            Some((*tab, *to_index))
        }

        fn apply_move(
            bar: &Entity<TabBar>,
            event: &Event,
            cx: &mut App,
        ) {
            if let Some(to) = moved_by(event) {
                bar.update(cx, |bar, cx| reorder(bar, to, cx));
            }
        }

        fn follow_moves(
            bar: &Entity<TabBar>,
            cx: &mut App,
        ) {
            cx.subscribe(bar, |bar, event: &Event, cx| apply_move(&bar, event, cx))
                .detach();
        }

        impl<'a> Rig<'a> {
            fn open(
                cx: &'a mut TestAppContext,
                (state, active): (SidebarState, u64),
                width: f32,
            ) -> Self {
                let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], active);
                let (bar, cx) = (harness.bar, harness.cx);
                let now = Rc::new(Cell::new(Instant::now()));
                let reading = Rc::clone(&now);
                bar.update(cx, |bar, _| bar.clock = Rc::new(move || reading.get()));
                cx.update(|_, cx| follow_moves(&bar, cx));
                cx.simulate_resize(size(px(width), px(400.0)));
                bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
                let mut rig = Self { bar, cx, now };
                rig.later(1000);
                rig
            }

            fn later(
                &mut self,
                millis: u64,
            ) {
                self.now.set(self.now.get() + Duration::from_millis(millis));
                self.bar.update(self.cx, |_, cx| cx.notify());
                self.cx.run_until_parked();
            }

            fn grab(
                &mut self,
                slot: &'static str,
            ) -> Hand {
                let slot = self.cx.debug_bounds(slot).expect(slot);
                let at = slot.center();
                let body = f32::from(slot.left()) + 3.0;
                self.cx
                    .simulate_mouse_down(at, MouseButton::Left, Modifiers::none());
                Hand { at, body }
            }

            fn drag(
                &mut self,
                to: Point<Pixels>,
            ) {
                let none = Modifiers::none();
                self.cx.simulate_mouse_move(to, MouseButton::Left, none);
                self.cx.simulate_mouse_move(to, MouseButton::Left, none);
                self.cx.run_until_parked();
            }

            fn release(
                &mut self,
                at: Point<Pixels>,
            ) {
                self.cx
                    .simulate_mouse_up(at, MouseButton::Left, Modifiers::none());
                self.cx.run_until_parked();
            }

            fn lose_the_button(&mut self) {
                let off = point(px(400.0), px(300.0));
                self.cx.simulate_mouse_move(off, None, Modifiers::none());
                self.cx.run_until_parked();
            }

            fn pane(&mut self) -> (f32, f32) {
                let (left, right) = self.bar.read_with(self.cx, TabBar::edge_merge);
                (hundredths(left), hundredths(right))
            }

            fn outline(&mut self) -> (f32, f32) {
                let drawn = self.cx.update(|window, _| outlines(window));
                let (from, to) = *drawn.last().expect("a joined outline");
                (hundredths(from), hundredths(to))
            }
        }

        #[derive(Clone, Copy)]
        struct Hand {
            at: Point<Pixels>,
            body: f32,
        }

        impl Hand {
            fn holding_the_tab_at(
                self,
                left: f32,
            ) -> Point<Pixels> {
                self.at + point(px(left - self.body), px(0.0))
            }
        }

        fn hundredths(value: f32) -> f32 {
            (value * 100.0).round() / 100.0
        }

        fn outlines(window: &Window) -> Vec<(f32, f32)> {
            let (mut paints, mut curves, mut tiles) = (Vec::new(), Vec::new(), Vec::new());
            for path in &window.rendered_scene().paths {
                path.append_to(&mut paints, &mut curves, &mut tiles);
            }
            let scale = window.scale_factor();
            let seen = paints.iter().filter(|paint| !paint.color.is_transparent());
            seen.map(|paint| {
                let left = paint.bounds.origin.x.as_f32();
                let right = left + paint.bounds.size.width.as_f32();
                (left / scale, right / scale)
            })
            .collect()
        }

        #[gpui::test]
        fn the_dragged_active_tab_and_the_corner_merge_as_the_hand_nears_the_left_edge(
            cx: &mut TestAppContext
        ) {
            let mut rig = Rig::open(cx, (SidebarState::Open, 2), ROOMY);
            let hand = rig.grab("tab-slot-1");
            let path = [
                (100.0, 0.0, 12.0),
                (6.0, 0.5, 6.0),
                (3.0, 0.75, 3.0),
                (0.0, 1.0, 0.0),
                (-40.0, 1.0, 0.0),
                (9.0, 0.25, 9.0),
                (100.0, 0.0, 12.0),
            ];
            for (left, merged, flare) in path {
                rig.drag(hand.holding_the_tab_at(left));
                assert_eq!(rig.pane(), (merged, 0.0), "the corner at {left}");
                assert_eq!(rig.outline().0, left.max(0.0) - flare, "drawn at {left}");
            }
        }

        #[gpui::test]
        fn the_dragged_active_tab_merges_with_a_right_edge_it_can_reach(cx: &mut TestAppContext) {
            let width = TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP;
            let mut rig = Rig::open(cx, (SidebarState::OpenRight, 1), width);
            let hand = rig.grab("tab-slot-0");
            let flush = width - 234.0;
            for (short, merged, flare) in [(100.0, 0.0, 12.0), (6.0, 0.5, 6.0), (0.0, 1.0, 0.0)] {
                rig.drag(hand.holding_the_tab_at(flush - short));
                assert_eq!(rig.pane(), (0.0, merged), "the corner {short} short");
                assert_eq!(
                    rig.outline().1,
                    width - short + flare,
                    "drawn {short} short"
                );
            }
            rig.release(hand.holding_the_tab_at(flush));
            assert_eq!(rig.pane(), (0.0, 1.0), "held where it was let go");
        }

        #[gpui::test]
        fn letting_go_carries_on_from_where_the_hand_left_the_corner(cx: &mut TestAppContext) {
            let mut rig = Rig::open(cx, (SidebarState::Open, 2), ROOMY);
            let hand = rig.grab("tab-slot-1");
            rig.drag(hand.holding_the_tab_at(6.0));
            rig.release(hand.holding_the_tab_at(6.0));
            assert_eq!(rig.pane(), (0.5, 0.0), "no jump");
            assert_eq!(rig.outline(), (0.0, 252.0), "no jump");
            rig.later(60);
            let (on_the_way, _) = rig.pane();
            assert!(0.5 < on_the_way && on_the_way < 1.0, "{on_the_way}");
            rig.later(200);
            assert_eq!(rig.pane(), (1.0, 0.0), "settled");
            assert_eq!(rig.outline(), (0.0, 246.0), "one straight side");
        }

        #[gpui::test]
        fn a_tab_held_at_the_edge_keeps_the_corner_while_the_hand_stays_near_the_row(
            cx: &mut TestAppContext
        ) {
            let mut rig = Rig::open(cx, (SidebarState::Open, 1), ROOMY);
            let hand = rig.grab("tab-slot-0");
            rig.drag(hand.at + point(px(40.0), px(0.0)));
            for down in [0.0, 20.0, 36.0, -30.0] {
                rig.drag(hand.at + point(px(-20.0), px(down)));
                assert_eq!(rig.pane(), (1.0, 0.0), "{down} off the grab");
                assert_eq!(rig.outline(), (0.0, 246.0), "{down} off the grab");
            }
            rig.release(hand.at + point(px(-20.0), px(20.0)));
            assert_eq!(rig.pane(), (1.0, 0.0), "no jump");
        }

        #[gpui::test]
        fn a_cancelled_drag_puts_the_corner_back_with_the_tab(cx: &mut TestAppContext) {
            let first = (1, "tab-slot-0", (1.0, (0.0, 246.0)));
            let second = (2, "tab-slot-1", (0.0, (228.0, 486.0)));
            for (active, slot, (home, drawn)) in [first, second] {
                let mut app = cx.new_app();
                let mut rig = Rig::open(&mut app, (SidebarState::Open, active), ROOMY);
                let hand = rig.grab(slot);
                rig.drag(hand.holding_the_tab_at(100.0));
                rig.drag(hand.holding_the_tab_at(6.0));
                assert_eq!(rig.pane(), (0.5, 0.0), "held");
                rig.lose_the_button();
                rig.later(300);
                assert_eq!(rig.pane(), (home, 0.0), "tab {active} is home again");
                assert_eq!(rig.outline(), drawn, "tab {active}'s own outline");
            }
        }

        #[gpui::test]
        fn off_the_strip_the_corner_follows_the_tab_left_in_its_slot(cx: &mut TestAppContext) {
            let mut rig = Rig::open(cx, (SidebarState::Open, 1), ROOMY);
            let hand = rig.grab("tab-slot-0");
            rig.drag(hand.holding_the_tab_at(100.0));
            let panes = point(px(400.0), px(300.0));
            rig.drag(panes);
            assert_eq!(rig.pane(), (0.0, 0.0), "no jump");
            rig.later(300);
            assert_eq!(rig.pane(), (1.0, 0.0), "flush as the faded tab is");
            let joined = rig.cx.update(|window, _| outlines(window));
            assert_eq!(joined, [(0.0, 246.0)], "the carried tab floats unjoined");
            rig.drag(hand.holding_the_tab_at(100.0));
            rig.later(300);
            assert_eq!(rig.pane(), (0.0, 0.0), "back in the hand");
            rig.drag(panes);
            rig.later(300);
            rig.release(panes);
            assert_eq!(rig.pane(), (1.0, 0.0), "dropped outside");
        }

        #[gpui::test]
        fn the_corner_follows_the_active_tab_as_it_slides_out_of_another_s_way(
            cx: &mut TestAppContext
        ) {
            let mut rig = Rig::open(cx, (SidebarState::Open, 1), ROOMY);
            let hand = rig.grab("tab-slot-1");
            rig.drag(hand.holding_the_tab_at(0.0));
            assert_eq!(rig.pane(), (1.0, 0.0), "not yet moved");
            rig.later(300);
            assert_eq!(rig.pane(), (0.0, 0.0), "slid away");
            rig.release(hand.holding_the_tab_at(0.0));
            assert_eq!(rig.pane(), (0.0, 0.0), "second now");
        }

        #[gpui::test]
        fn a_tab_scrolled_into_view_by_choosing_it_still_eases_the_corner(cx: &mut TestAppContext) {
            let mut rig = Rig::open(cx, (SidebarState::Open, 1), 200.0);
            let tabs: Vec<_> = (1..=4).map(|id| view(id, &["a"])).collect();
            for (active, merged) in [(4, 0.0), (1, 1.0)] {
                let chosen = Some(TabId(active));
                rig.bar
                    .update(rig.cx, |bar, cx| bar.set_tabs(tabs.clone(), chosen, cx));
                rig.later(0);
                let held = rig.pane().0;
                assert!((held - merged).abs() > 0.5, "not there at once: {held}");
                rig.later(300);
                assert_eq!(rig.pane(), (merged, 0.0), "tab {active}");
            }
        }

        #[gpui::test]
        fn scrolling_and_resizing_move_the_corner_at_once(cx: &mut TestAppContext) {
            let width = TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP;
            let mut rig = Rig::open(cx, (SidebarState::OpenRight, 2), ROOMY);
            rig.cx.simulate_resize(size(px(width), px(400.0)));
            rig.cx.run_until_parked();
            assert_eq!(rig.pane(), (0.0, 1.0), "resized");
            rig.cx.simulate_resize(size(px(ROOMY), px(400.0)));
            rig.cx.run_until_parked();
            assert_eq!(rig.pane(), (0.0, 0.0), "resized back");
            let mut app = rig.cx.new_app();
            let mut rig = Rig::open(&mut app, (SidebarState::Open, 1), ROOMY);
            let over_the_strip = point(px(100.0), px(21.0));
            rig.cx
                .simulate_mouse_move(over_the_strip, None, Modifiers::none());
            rig.cx.simulate_event(ScrollEvent {
                position: over_the_strip,
                delta: ScrollDelta::Pixels(point(px(30.0), px(0.0))),
                ..Default::default()
            });
            rig.cx.run_until_parked();
            assert_eq!(rig.pane(), (1.0, 0.0), "wheeled past the start");
            assert_eq!(rig.outline(), (0.0, 246.0), "as it is drawn");
        }
    }
}
