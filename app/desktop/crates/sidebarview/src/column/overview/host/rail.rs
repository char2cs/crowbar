mod host_icon;
mod host_tab;

pub(crate) use host_icon::{BUTTON_GLYPH, host_icon};

use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Background, BoxShadow, Context, Div, FontWeight, InteractiveElement, IntoElement,
    MouseButton, ParentElement, ScrollHandle, StatefulInteractiveElement, Styled, Window, div,
    hsla, linear_color_stop, linear_gradient, point, px,
};
use sidebar::DockSide;
use ui::{ClickTarget as _, Icon, IconName, Pose, Surface, Theme, radius};

use crate::column::overview::{Overview, Shares};
use crate::panels::washed_on_hover;
use crate::sidebar::{
    FOOT_HEIGHT, HEADER_HEIGHT, ICON_LARGE, RAIL_WIDTH, SCALED_BODY, SPACE_MD, SPACE_SM, Sidebar,
    claim_press,
};

const BACK_HEIGHT: f32 = 36.0;
const SHEEN_ALPHA: f32 = 0.08;
const SHADE_ALPHA: f32 = 0.04;
const SHADE_OFFSET: f32 = 9.0;
const SHADE_BLUR: f32 = 17.0;
const TO_RIGHT: f32 = 90.0;
const TO_LEFT: f32 = 270.0;

fn sheen(side: DockSide) -> Background {
    let angle = match side {
        DockSide::Left => TO_RIGHT,
        DockSide::Right => TO_LEFT,
    };
    let clear = linear_color_stop(hsla(0.0, 0.0, 1.0, 0.0), 0.0);
    let lit = linear_color_stop(hsla(0.0, 0.0, 1.0, SHEEN_ALPHA), 1.0);
    linear_gradient(angle, clear, lit)
}

fn shade(side: DockSide) -> Vec<BoxShadow> {
    let toward = match side {
        DockSide::Left => SHADE_OFFSET,
        DockSide::Right => -SHADE_OFFSET,
    };
    vec![BoxShadow {
        color: hsla(0.0, 0.0, 0.0, SHADE_ALPHA),
        offset: point(px(toward), px(0.0)),
        blur_radius: px(SHADE_BLUR),
        spread_radius: px(0.0),
        inset: false,
    }]
}

impl Sidebar {
    pub(crate) fn shell_shift(
        &self,
        side: DockSide,
    ) -> f32 {
        let shift = self.overview_shares().map_or(0.0, Shares::shift);
        match side {
            DockSide::Left => shift,
            DockSide::Right => -shift,
        }
    }

    pub(crate) fn rail(
        &self,
        side: DockSide,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let place = px(self.overview_shares()?.rail_offset());
        let theme = Theme::of(window, cx);
        let family = theme.ui_family();
        let ink = theme.palette(Surface::Chrome).foreground();
        let rail = div()
            .id("overview-rail")
            .debug_selector(|| "overview-rail".into())
            .absolute()
            .top_0()
            .bottom_0()
            .w(px(RAIL_WIDTH))
            .flex()
            .flex_col()
            .occlude()
            .text_color(ink)
            .font_family(family)
            .bg(sheen(side))
            .shadow(shade(side))
            .when(side == DockSide::Left, |rail| rail.left(place))
            .when(side == DockSide::Right, |rail| rail.right(place))
            .child(div().flex_none().h(px(HEADER_HEIGHT)))
            .child(self.host_tabs(window, cx))
            .child(Self::back_foot(window, cx))
            .child(self.swipe_input(cx));
        Some(Self::window_ground(rail, cx).into_any_element())
    }

    fn host_tabs(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let viewed = self.data.shown_host();
        let view = self.overview.as_ref();
        let scroll = view.map_or_else(ScrollHandle::new, Overview::hosts_scroll);
        let hosts = self.data.hosts();
        let tabs: Vec<AnyElement> = hosts
            .iter()
            .map(|host| {
                let chosen = Pose::from(viewed.as_ref() == Some(&host.id));
                Self::host_tab(host, chosen, window, cx)
            })
            .collect();
        div()
            .id("overview-hosts")
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .overflow_y_scroll()
            .track_scroll(&scroll)
            .children(tabs)
            .child(Self::add_host_tab(window, cx))
            .into_any_element()
    }

    fn back_foot(
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let back = div()
            .id("rail-back")
            .debug_selector(|| "rail-back".into())
            .flex()
            .flex_1()
            .items_center()
            .justify_center()
            .gap(SPACE_SM)
            .h(px(BACK_HEIGHT))
            .rounded(radius::LG)
            .text_size(SCALED_BODY)
            .font_weight(FontWeight::MEDIUM)
            .cursor_pointer()
            .click_target()
            .on_mouse_down(MouseButton::Left, claim_press)
            .child(Icon::new(IconName::ArrowLeft).size(ICON_LARGE))
            .child("Back")
            .on_click(cx.listener(|this, _, _, cx| this.close_overview(cx)));
        let back = washed_on_hover(back, &palette);
        div()
            .flex()
            .flex_none()
            .items_center()
            .h(px(FOOT_HEIGHT))
            .px(SPACE_MD)
            .child(back)
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Bounds, Entity, Pixels, Point, Quad, ScaledPixels, VisualTestContext, size};
    use sidebar::{DockSide, HostId, Visibility};
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, open_floating, press};

    const FRAME: Duration = Duration::from_millis(16);

    type Opened<'a> = (Rc<Recorder>, Entity<Sidebar>, &'a mut VisualTestContext);

    fn still(
        cx: &mut TestAppContext,
        data: DemoShell,
    ) -> Opened<'_> {
        let (recorder, sidebar, cx) = open(cx, data);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        (recorder, sidebar, cx)
    }

    fn bounds(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).expect(selector)
    }

    fn window_width(cx: &mut VisualTestContext) -> f32 {
        cx.update(|window, _| f32::from(window.viewport_size().width))
    }

    #[gpui::test]
    fn the_rail_takes_the_window_edge_and_shifts_the_shell_without_resizing(
        cx: &mut TestAppContext
    ) {
        for (side, by) in [(DockSide::Left, 110.0), (DockSide::Right, -110.0)] {
            let (_, sidebar, cx) = still(&mut *cx, DemoShell::rich());
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let before = bounds(cx, "sidebar-header");
            assert_eq!(cx.debug_bounds("overview-rail"), None, "{side:?}");
            press(cx, "space-button");
            let after = bounds(cx, "sidebar-header");
            assert_eq!(f32::from(after.left() - before.left()), by, "{side:?}");
            assert_eq!(after.size, before.size, "{side:?}: never resized");
            let rail = bounds(cx, "overview-rail");
            assert_eq!(rail.size.width, px(110.0), "{side:?}");
            let edge = match side {
                DockSide::Left => f32::from(rail.left()),
                DockSide::Right => window_width(cx) - f32::from(rail.right()),
            };
            assert_eq!(edge, 0.0, "{side:?}");
        }
    }

    #[gpui::test]
    fn the_shifted_shell_keeps_the_content_inside_the_window(cx: &mut TestAppContext) {
        for side in [DockSide::Left, DockSide::Right] {
            let (_, sidebar, cx) = still(&mut *cx, DemoShell::rich());
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            press(cx, "space-button");
            let content = bounds(cx, "sidebar-content");
            assert!(f32::from(content.left()) >= 0.0, "{side:?}: {content:?}");
            let right = f32::from(content.right());
            assert!(right <= window_width(cx), "{side:?}: {content:?}");
        }
    }

    #[gpui::test]
    fn the_drawer_and_its_rail_move_together(cx: &mut TestAppContext) {
        let mut floating = open_floating(cx, DemoShell::rich());
        let cx = &mut floating.window;
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        cx.simulate_resize(size(px(600.0), px(800.0)));
        cx.run_until_parked();
        assert_eq!(bounds(cx, "sidebar-drawer").left(), px(0.0));
        press(cx, "space-button");
        assert_eq!(bounds(cx, "sidebar-drawer").left(), px(110.0));
        let rail = bounds(cx, "overview-rail");
        assert_eq!((rail.left(), rail.right()), (px(0.0), px(110.0)));
    }

    #[gpui::test]
    fn a_narrow_drawer_keeps_inside_the_window_beside_its_rail(cx: &mut TestAppContext) {
        let mut floating = open_floating(cx, DemoShell::rich());
        let cx = &mut floating.window;
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        cx.simulate_resize(size(px(360.0), px(800.0)));
        cx.run_until_parked();
        press(cx, "space-button");
        let drawer = bounds(cx, "sidebar-drawer");
        assert_eq!((drawer.left(), drawer.right()), (px(110.0), px(360.0)));
    }

    fn springing(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> bool {
        sidebar.read_with(cx, |this, _| {
            let view = this.overview.as_ref();
            view.is_some_and(|view| view.spring.is_running())
        })
    }

    #[gpui::test]
    fn at_rest_the_view_asks_for_no_more_frames(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let time = Rc::new(Cell::new(Instant::now()));
        let seen = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || seen.get()));
        press(cx, "space-button");
        assert!(springing(&sidebar, cx), "springing");
        let mut between = false;
        for _ in 0..120 {
            time.set(time.get() + FRAME);
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
            let left = f32::from(bounds(cx, "sidebar-header").left());
            between |= left > 0.0 && left < 110.0;
        }
        assert!(between, "followed the spring");
        assert!(!springing(&sidebar, cx), "at rest");
        assert_eq!(bounds(cx, "sidebar-header").left(), px(110.0));
    }

    fn filled_at(
        quad: &Quad,
        corner: Point<ScaledPixels>,
    ) -> bool {
        let left = quad.bounds.origin.x.as_f32() - corner.x.as_f32();
        let top = quad.bounds.origin.y.as_f32() - corner.y.as_f32();
        let fill = quad.background.as_solid();
        left.abs() < 1.0 && top.abs() < 1.0 && fill.is_some_and(|fill| fill.a > 0.0)
    }

    fn tinted(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> bool {
        let wanted = bounds(cx, selector).origin;
        cx.update(|window, _| {
            let corner = wanted.scale(window.scale_factor());
            let quads = window.painted_quads();
            quads.iter().any(|quad| filled_at(quad, corner))
        })
    }

    #[gpui::test]
    fn a_rail_host_is_entered_and_the_overview_closes(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        press(cx, "rail-host-devbox");
        assert_eq!(
            recorder.sent(),
            vec![Command::SelectHost(HostId::from("devbox"))]
        );
        assert!(!sidebar.read_with(cx, |this, _| this.is_overview_open()));
        assert_eq!(cx.debug_bounds("overview-rail"), None);
    }

    #[gpui::test]
    fn the_shown_rail_host_closes_the_overview_without_selecting_it_again(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        assert!(tinted(cx, "rail-host-local"));
        assert!(!tinted(cx, "rail-host-devbox"));
        press(cx, "rail-host-local");
        assert_eq!(recorder.sent(), vec![]);
        assert!(!sidebar.read_with(cx, |this, _| this.is_overview_open()));
    }

    #[gpui::test]
    fn back_closes(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        press(cx, "rail-back");
        assert!(!sidebar.read_with(cx, |this, _| this.is_overview_open()));
        assert_eq!(cx.debug_bounds("overview-rail"), None);
    }

    #[gpui::test]
    fn add_host_closes_and_sends(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        press(cx, "rail-add-host");
        assert_eq!(recorder.sent(), vec![Command::AddHost]);
        assert!(!sidebar.read_with(cx, |this, _| this.is_overview_open()));
    }

    #[gpui::test]
    fn hiding_the_sidebar_closes_the_view(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        assert!(!sidebar.read_with(cx, |this, _| this.is_overview_open()));
        assert_eq!(cx.debug_bounds("overview-rail"), None);
    }

    #[gpui::test]
    fn opening_from_a_hidden_sidebar_docks_it_first(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = still(cx, DemoShell::rich());
        sidebar.update_in(cx, Sidebar::toggle);
        sidebar.update_in(cx, Sidebar::open_overview);
        cx.run_until_parked();
        let shown = sidebar.read_with(cx, |this, _| this.panel.visibility());
        assert_eq!(shown, Visibility::Open);
        assert_eq!(bounds(cx, "overview-rail").left(), px(0.0));
    }
}
