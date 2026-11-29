use std::time::Instant;

use gpui::App;
use ui::Motion;

use crate::strip_metrics::{BODY_INSET, body_width};
use crate::tab::{FLARE, ShellLook, joins_pane};
use crate::tab_bar::TabBar;
use crate::tab_bar::edge_glides::EdgeGlides;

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
        self.merge.map_or((0.0, 0.0), |glides| glides.value(at))
    }

    pub(crate) fn aim_merge(
        &mut self,
        at: (Instant, Motion),
    ) {
        if self.row.size.width <= gpui::px(0.0) || self.tabs.is_empty() {
            self.merge = None;
            return;
        }
        let target = self.flush_merge(at);
        self.merge
            .get_or_insert_with(|| EdgeGlides::resting(target))
            .aim(target, at);
    }

    fn flush_merge(
        &self,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        let Some((left, right)) = self.flush_body(at) else {
            return (0.0, 0.0);
        };
        let width = f32::from(self.row.size.width);
        if self.sidebar.right_aligned() {
            return (0.0, reach(width - right, width - left));
        }
        (reach(left, right), 0.0)
    }

    fn flush_body(
        &self,
        (now, motion): (Instant, Motion),
    ) -> Option<(f32, f32)> {
        let index = self.sidebar.flush_index(self.tabs.len())?;
        let tab = self.tabs.get(index)?;
        let span = *self.slot_spans().get(index)?;
        if self.look_of(index) != ShellLook::Active || !joins_pane(tab.members.len()) {
            return None;
        }
        let strip = f32::from(self.strip_left() - self.row.origin.x);
        let moved = f32::from(self.scroll.offset().x) + self.shift(index, tab.id, (now, motion));
        let left = strip + span.x + moved + BODY_INSET;
        Some((left, left + body_width(span.width)))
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

    use gpui::{TestAppContext, VisualTestContext, px, size};
    use ui::Motion;

    use crate::tab_bar::TabBar;
    use crate::tab_bar::sidebar_state::SidebarState;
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
    ) -> (gpui::Entity<TabBar>, &mut VisualTestContext) {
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

    #[gpui::test]
    fn with_the_sidebar_on_the_right_the_tabs_sit_right_and_the_last_is_flush(
        cx: &mut TestAppContext
    ) {
        let (bar, cx) = opened(cx, (SidebarState::OpenRight, 2));
        assert_eq!(stands(cx, "tab-slot-1").1, 0.0);
        assert_eq!(bar.read_with(cx, TabBar::edge_merge), (0.0, 1.0));
    }

    #[gpui::test]
    fn only_a_tab_that_really_sits_at_the_edge_merges(cx: &mut TestAppContext) {
        let cases = [
            (SidebarState::Open, 2),
            (SidebarState::OpenRight, 1),
            (SidebarState::ClosedLeft, 1),
            (SidebarState::ClosedRight, 2),
        ];
        for case in cases {
            let (bar, cx) = opened(cx, case);
            let merged = bar.read_with(cx, TabBar::edge_merge);
            assert_eq!(merged, (0.0, 0.0), "{case:?}");
        }
    }

    fn merge_of(
        bar: &gpui::Entity<TabBar>,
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
        let off_the_strip = gpui::point(px(300.0), px(200.0));
        cx.simulate_mouse_move(off_the_strip, None, gpui::Modifiers::none());
        assert_eq!(merge_of(&bar, cx), (1.0, 0.0), "at rest");
        bar.update(cx, |bar, cx| {
            bar.scroll.set_offset(gpui::point(px(-300.0), px(0.0)));
            cx.notify();
        });
        assert_eq!(merge_of(&bar, cx), (0.0, 0.0), "scrolled away");
        let last = Some(layout::TabId(12));
        bar.update(cx, |bar, cx| bar.set_tabs(tabs.clone(), last, cx));
        assert_eq!(merge_of(&bar, cx), (0.0, 0.0), "the last tab");
        let first = Some(layout::TabId(1));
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
        let off_the_strip = gpui::point(px(300.0), px(200.0));
        bar.update(cx, |bar, cx| bar.hover_at((off_the_strip, None), cx));
        assert_eq!(merge_of(&bar, cx), (1.0, 0.0), "joined again");
    }

    #[gpui::test]
    fn a_gap_in_right_aligned_tabs_opens_leftward_and_keeps_them_on_the_strip(
        cx: &mut TestAppContext
    ) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b", "c"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        cx.simulate_resize(size(px(900.0), px(400.0)));
        bar.update(cx, |bar, cx| bar.set_sidebar(SidebarState::OpenRight, cx));
        merge_of(&bar, cx);
        let first = cx.debug_bounds("tab-slot-0").expect("slot").left();
        let subject = layout::DragSubject::Pane(protocol::PaneId::new("c").expect("id"));
        let over_tab_one = gpui::point(first + px(100.0), px(21.0));
        bar.update(cx, |bar, cx| {
            bar.hover_at((over_tab_one, Some(&subject)), cx);
        });
        merge_of(&bar, cx);
        let one = cx.debug_bounds("tab-slot-0").expect("slot").left();
        assert!(one < first, "tab one makes room leftward");
        assert_eq!(stands(cx, "tab-slot-1").1, 0.0, "tab two stays put");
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
        let second = Some(layout::TabId(2));
        bar.update(cx, |bar, cx| bar.set_tabs(tabs, second, cx));
        let seen = [0, 40, 400].map(|step| {
            now.set(now.get() + Duration::from_millis(step));
            merge_of(&bar, cx).0
        });
        assert_eq!((seen[0], seen[2]), (1.0, 0.0), "{seen:?}");
        assert!(0.0 < seen[1] && seen[1] < 1.0, "on its way: {seen:?}");
    }
}
