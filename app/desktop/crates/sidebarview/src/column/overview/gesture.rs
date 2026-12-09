mod drawing;
#[cfg(test)]
mod test_support;

use gpui::{Context, Pixels, Point, ScrollHandle, Window};
use sidebar::{DockSide, Mode, OverviewStance, OverviewStep, SwipeSample};

use crate::column::overview::Overview;
use crate::sidebar::Sidebar;

const END_SLACK: f32 = 1.0;

impl Overview {
    fn scrolls_on(
        &self,
        at: Point<Pixels>,
    ) -> bool {
        let settle = self.settle.as_ref();
        let lag = settle.map_or(0.0, |settle| settle.lag(self.progress()));
        let list = self.list.as_ref();
        list.is_some_and(|list| has_below(list, at, lag)) || has_below(&self.hosts, at, 0.0)
    }
}

fn has_below(
    handle: &ScrollHandle,
    at: Point<Pixels>,
    held_back: f32,
) -> bool {
    let below = f32::from(handle.max_offset().y + handle.offset().y) - held_back;
    handle.bounds().contains(&at) && below > END_SLACK
}

impl Sidebar {
    pub(crate) fn feed_overview(
        &mut self,
        sample: SwipeSample,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> OverviewStep {
        let stance = self.overview_stance(window.mouse_position());
        let step = self.pull.feed(sample, stance, self.clock.now());
        self.draw_step(step, window, cx);
        step
    }

    pub(crate) fn drop_unseen_overview(&mut self) {
        let side = self.panel.side();
        let seen = |view: &Overview| view.stance(side).is_some();
        self.overview = self.overview.take().filter(seen);
    }

    fn overview_stance(
        &mut self,
        at: Point<Pixels>,
    ) -> OverviewStance {
        let side = self.panel.side();
        let view = self.overview.as_ref();
        let shown = view.and_then(|view| Some((view, view.stance(side)?)));
        match shown {
            Some((view, OverviewStance::Open(side))) if !view.scrolls_on(at) => {
                OverviewStance::AtEnd(side)
            },
            Some((_, stance)) => stance,
            None => self.closed_stance(side),
        }
    }

    fn closed_stance(
        &mut self,
        side: DockSide,
    ) -> OverviewStance {
        let chats = self.scope.shown(self.mode, self.data.focus()) == Mode::Chats;
        let busy = self.space.is_some() || self.drag.lifted.is_some();
        let pullable = chats && !busy && self.is_tree_at_top();
        if pullable {
            return OverviewStance::AtTop(side);
        }
        OverviewStance::Scrolled
    }

    fn is_tree_at_top(&mut self) -> bool {
        let Some(project) = self.data.active_project() else {
            return true;
        };
        self.scrolls.of_space(&project).offset().y >= Pixels::ZERO
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, size};
    use sidebar::DockSide;

    use super::test_support::*;
    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_swipe_toward_the_edge_closes_from_the_column_or_the_rail(cx: &mut TestAppContext) {
        let cases = [
            (DockSide::Left, 250.0, -1.0),
            (DockSide::Left, 40.0, -1.0),
            (DockSide::Right, WINDOW.0 - 250.0, 1.0),
            (DockSide::Right, WINDOW.0 - 40.0, 1.0),
        ];
        for (side, x, outward) in cases {
            let mut fingers = Fingers::on(&mut *cx, DemoShell::rich());
            fingers
                .sidebar
                .update(fingers.cx, |this, cx| this.dock_to(side, cx));
            let home = fingers.left("sidebar-header");
            fingers.open_at_once();
            fingers.at = (x, 300.0);
            fingers.land();
            fingers.drag(125.0 * outward, 0.0);
            let moved = (fingers.left("sidebar-header") - home).abs();
            assert_eq!(moved, 55.0, "{side:?} at {x}");
            fingers.lift();
            assert_eq!(fingers.view(), (false, false), "{side:?} at {x}");
        }
    }

    #[gpui::test]
    fn a_swipe_short_of_closing_springs_open_again(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.open_at_once();
        fingers.land();
        fingers.drag(-30.0, 0.0);
        fingers.rest_then_lift();
        assert_eq!((fingers.view(), fingers.shift()), ((true, true), 110.0));
        fingers.land();
        fingers.drag(30.0, 0.0);
        assert_eq!(fingers.shift(), 110.0, "inward does nothing");
    }

    #[gpui::test]
    fn a_swipe_up_from_the_end_closes_following_the_fingers(cx: &mut TestAppContext) {
        for side in [DockSide::Left, DockSide::Right] {
            let mut fingers = Fingers::listing(&mut *cx, side, SHORT);
            fingers.scroll_to_end();
            let end = fingers.tree_offset();
            assert!(end > 0.0, "{side:?}: scrolls");
            assert_eq!(fingers.view(), (true, true), "{side:?}");
            let open = fingers.shift();
            fingers.swipe_up(50.0);
            assert_eq!((fingers.shift() - open).abs(), 22.0, "{side:?}");
            fingers.drag(0.0, -75.0);
            assert_eq!((fingers.shift() - open).abs(), 55.0, "{side:?}");
            fingers.rest_then_lift();
            assert_eq!((fingers.shift() - open).abs(), 55.0, "{side:?}");
            fingers.drag(0.0, -90.0);
            fingers.frames(FRAMES);
            assert_eq!(fingers.view(), (false, false), "{side:?}");
        }
    }

    #[gpui::test]
    fn a_list_that_fits_is_at_its_end_at_once(cx: &mut TestAppContext) {
        let mut fingers = Fingers::listing(cx, DockSide::Left, 1400.0);
        fingers.swipe_up(125.0);
        fingers.lift();
        fingers.frames(FRAMES);
        assert_eq!(fingers.tree_offset(), 0.0);
        assert_eq!(fingers.view(), (false, false));
    }

    #[gpui::test]
    fn arriving_at_the_end_only_scrolls(cx: &mut TestAppContext) {
        let mut fingers = Fingers::listing(cx, DockSide::Left, SHORT);
        let open = fingers.shift();
        fingers.swipe_up(40.0);
        assert!(fingers.tree_offset() > 0.0, "mid-list scrolls");
        fingers.drag(0.0, -4000.0);
        fingers.drag(0.0, -200.0);
        fingers.lift();
        fingers.drag(0.0, -200.0);
        fingers.frames(FRAMES);
        assert_eq!((fingers.view(), fingers.shift()), ((true, true), open));
        fingers.swipe_up(125.0);
        fingers.lift();
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (false, false), "the next one closes");
    }

    #[gpui::test]
    fn a_swipe_up_off_the_list_closes_from_any_scroll(cx: &mut TestAppContext) {
        for part in [
            "space-search",
            "overview-new",
            "rail-host-devbox",
            "rail-back",
        ] {
            let mut fingers = Fingers::listing(&mut *cx, DockSide::Left, 600.0);
            fingers.cx.simulate_resize(size(px(WINDOW.0), px(SHORT)));
            fingers.frames(2);
            fingers.over(part);
            assert_eq!(fingers.tree_offset(), 0.0, "{part}: mid-list");
            fingers.swipe_up(125.0);
            fingers.lift();
            fingers.frames(FRAMES);
            assert_eq!(fingers.view(), (false, false), "{part}");
        }
    }

    #[gpui::test]
    fn a_host_rail_that_scrolls_closes_only_from_its_end(cx: &mut TestAppContext) {
        let mut fingers = Fingers::listing(cx, DockSide::Left, 170.0);
        fingers.over("rail-host-local");
        fingers.swipe_up(30.0);
        fingers.drag(0.0, -4000.0);
        fingers.lift();
        fingers.frames(2);
        assert_eq!(fingers.view(), (true, true), "mid-rail scrolls");
        fingers.over("rail-add-host");
        fingers.swipe_up(125.0);
        fingers.lift();
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (false, false));
    }

    #[gpui::test]
    fn hits_close_only_from_their_end(cx: &mut TestAppContext) {
        let mut fingers = Fingers::listing(cx, DockSide::Left, 600.0);
        fingers.over("space-search");
        let field = point(px(fingers.at.0), px(fingers.at.1));
        fingers.cx.simulate_click(field, gpui::Modifiers::none());
        fingers.cx.simulate_input("a");
        fingers.cx.simulate_resize(size(px(WINDOW.0), px(170.0)));
        fingers.frames(2);
        fingers.at = (250.0, 105.0);
        assert_eq!(fingers.list_offset(), 0.0, "mid-hits");
        fingers.swipe_up(20.0);
        fingers.lift();
        fingers.frames(2);
        assert!(fingers.list_offset() > 0.0, "the hits scrolled");
        assert_eq!(fingers.view(), (true, true));
        fingers.scroll_to_end();
        fingers.swipe_up(125.0);
        fingers.lift();
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (false, false));
    }

    #[gpui::test]
    fn a_small_swipe_up_springs_back_to_the_end(cx: &mut TestAppContext) {
        let mut fingers = Fingers::listing(cx, DockSide::Left, SHORT);
        fingers.scroll_to_end();
        let (open, end) = (fingers.shift(), fingers.tree_offset());
        fingers.swipe_up(30.0);
        let held = fingers.shift();
        assert!(held < open, "followed");
        fingers.rest_then_lift();
        assert_eq!(fingers.shift(), held, "springs from the drawn place");
        fingers.frames(FRAMES);
        assert_eq!((fingers.view(), fingers.shift()), ((true, true), open));
        assert_eq!(fingers.tree_offset(), end);
    }

    #[gpui::test]
    fn a_swipe_up_on_a_view_still_springing_back_is_not_dropped(cx: &mut TestAppContext) {
        for waited in 1..40 {
            let mut fingers = Fingers::listing(&mut *cx, DockSide::Left, SHORT);
            fingers.scroll_to_end();
            fingers.swipe_up(30.0);
            fingers.rest_then_lift();
            fingers.frames(waited);
            fingers.land();
            let drawn = fingers.shift();
            fingers.drag(0.0, -125.0);
            assert!(fingers.shift() < drawn - 40.0, "after {waited} frames");
        }
    }

    #[gpui::test]
    fn fingers_catch_a_view_closing_upwards_where_it_is(cx: &mut TestAppContext) {
        let mut fingers = Fingers::listing(cx, DockSide::Left, SHORT);
        fingers.scroll_to_end();
        fingers.swipe_up(125.0);
        fingers.rest_then_lift();
        fingers.frames(3);
        let drawn = fingers.shift();
        assert!(drawn > 5.0 && drawn < 55.0, "on its way: {drawn}");
        fingers.land();
        fingers.frames(10);
        assert_eq!(fingers.shift(), drawn, "held, no jump");
        fingers.drag(0.0, 125.0);
        assert!((fingers.shift() - drawn - 55.0).abs() <= 1.0, "back");
        fingers.lift();
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (true, true));
    }

    #[gpui::test]
    fn fingers_catch_a_closing_view_where_it_is(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers
            .sidebar
            .update_in(fingers.cx, Sidebar::open_overview);
        fingers.frames(FRAMES);
        fingers.sidebar.update(fingers.cx, Sidebar::close_overview);
        fingers.frames(5);
        let drawn = fingers.shift();
        assert!(drawn > 5.0 && drawn < 105.0, "on its way: {drawn}");
        fingers.land();
        assert_eq!(fingers.shift(), drawn, "no jump");
        fingers.frames(10);
        assert_eq!(fingers.shift(), drawn, "held");
        fingers.drag(25.0, 0.0);
        assert!((fingers.shift() - drawn - 11.0).abs() <= 1.0, "a tenth on");
    }

    #[gpui::test]
    fn fingers_catching_an_opening_pull_hold_its_dip(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 125.0);
        fingers.lift();
        fingers.frames(3);
        fingers.land();
        let drawn = fingers.top("overview-head");
        fingers.frames(10);
        assert_eq!(fingers.top("overview-head"), drawn);
        fingers.lift();
        fingers.frames(FRAMES);
        assert!(fingers.top("overview-head") < drawn, "returns on release");
    }
}
