use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, App, Context, Div, Hsla, InteractiveElement, IntoElement, MouseButton,
    ParentElement, Pixels, Point, Stateful, Styled, Window, div, point, px,
};
use sidebar::{DockSide, Visibility};
use ui::{Motion, Surface, Theme};

use crate::sidebar::Sidebar;
use crate::sidebar::geometry::layout::geometry::Geometry;
use crate::sidebar::geometry::scale::PEEK_INSET;

const CARD_EDGE: f32 = 1.0;
const FRAME_SHADOW: f32 = 0.2;
const SCRIM_ALPHA: f32 = 0.3;
const DRAWER_SHADOW: f32 = 0.1;

fn floating_fill(theme: &Theme) -> Hsla {
    theme.palette(Surface::Chrome).sidebar_solid()
}

impl Sidebar {
    pub fn header_shift(
        &self,
        window: &Window,
        cx: &App,
    ) -> Point<Pixels> {
        let container = Self::container_width(window);
        let geometry = Geometry::new(container, self.live_width(container), self.panel);
        let motion = Motion::of(cx);
        let carried = geometry.side == DockSide::Left && self.peek.is_shown(motion);
        if !carried || geometry.is_drawer() {
            return Point::default();
        }
        let shift = px((PEEK_INSET + CARD_EDGE) * self.peek.position(motion));
        point(shift, shift)
    }

    pub(super) fn floating(
        &mut self,
        geometry: &Geometry,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let motion = Motion::of(cx);
        if !geometry.is_drawer() && !self.peek.is_shown(motion) {
            return None;
        }
        let layer = div().absolute().size_full();
        if geometry.is_drawer() {
            let drawer = self.drawer(geometry, window, cx);
            return Some(
                layer
                    .occlude()
                    .child(Self::scrim(cx))
                    .child(ui::Shaped::solid(drawer, px(0.0)))
                    .children(self.rail(geometry.side, window, cx))
                    .into_any_element(),
            );
        }
        let width = self
            .panel
            .preferred()
            .min(geometry.container - 2.0 * PEEK_INSET);
        let slide = self.peek.position(motion);
        let card = ui::Shaped::solid(
            self.card((geometry.side, width, slide), window, cx),
            ui::radius::XL,
        );
        let area = self.peek_area(card, window, cx);
        Some(layer.child(area).into_any_element())
    }

    fn drawer(
        &mut self,
        geometry: &Geometry,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let ground = floating_fill(&Theme::of(window, cx));
        let shift = self.shell_shift(geometry.side);
        let width = self.panel.preferred().min(geometry.container - shift.abs());
        div()
            .absolute()
            .top_0()
            .bottom_0()
            .w(px(width))
            .bg(ground)
            .shadow(ui::shadow::xl(DRAWER_SHADOW))
            .debug_selector(|| "sidebar-drawer".into())
            .when(geometry.side == DockSide::Left, |d| d.left(px(shift)))
            .when(geometry.side == DockSide::Right, |d| d.right(px(-shift)))
            .occlude()
            .child(self.body((width, ground), window, cx))
    }

    fn card(
        &mut self,
        placement: (DockSide, f32, f32),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let (side, width, slide) = placement;
        let ground = floating_fill(&Theme::of(window, cx));
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let inset = PEEK_INSET - (width + PEEK_INSET) * (1.0 - slide);
        div()
            .absolute()
            .top(px(PEEK_INSET))
            .bottom(px(PEEK_INSET))
            .w(px(width))
            .rounded(ui::radius::XL)
            .overflow_hidden()
            .debug_selector(|| "sidebar-peek-card".into())
            .border(px(CARD_EDGE))
            .border_color(palette.border())
            .bg(ground)
            .shadow(ui::shadow::lg(FRAME_SHADOW))
            .when(side == DockSide::Left, |d| d.left(px(inset)))
            .when(side == DockSide::Right, |d| d.right(px(inset)))
            .child(self.body((width, ground), window, cx))
    }

    fn scrim(cx: &mut Context<'_, Self>) -> Stateful<Div> {
        div()
            .id("sidebar-scrim")
            .absolute()
            .size_full()
            .bg(gpui::hsla(0.0, 0.0, 0.0, SCRIM_ALPHA))
            .on_mouse_down(
                MouseButton::Left,
                cx.listener(|this, _, _, cx| this.dismiss_floating(cx)),
            )
    }

    pub(super) fn dismiss_floating(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.peek.slide_to(0.0, Motion::of(cx));
        if self.panel.visibility() == Visibility::Open {
            self.panel.toggle();
            self.panel_changed(cx);
        }
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Bounds, Entity, Pixels, ScaledPixels, VisualTestContext, point, size};
    use ui::{Appearance, SpaceTint, ThemeMode};

    use super::*;
    use crate::chrome::Peek;
    use crate::test_support::prelude::*;

    const SHORT: f32 = 200.0;
    const ONE_ROW_DOWN: f32 = 30.0;
    const PAST_THE_SLIDE: Duration = Duration::from_secs(1);
    const DEVICE_PIXEL: f32 = 1.5;
    const ROUNDING: f32 = 0.001;

    #[derive(Debug, Clone, Copy)]
    enum Shown {
        Docked,
        Drawer,
        Peeked,
    }

    #[test]
    fn peek_and_drawer_fill_is_opaque_in_light_and_dark() {
        let tint = SpaceTint::of(gpui::rgb(0x0033_6699), Appearance::Dark);
        let cases = [
            ("light", Theme::default().with_mode(ThemeMode::Light)),
            ("dark", Theme::default().with_mode(ThemeMode::Dark)),
            ("tinted", Theme::default().with_tint(tint)),
        ];
        for (name, theme) in cases {
            let fill = floating_fill(&theme);
            assert!((fill.a - 1.0).abs() < f32::EPSILON, "{name}: {fill:?}");
        }
    }

    fn show(
        shown: Shown,
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) {
        let width = match shown {
            Shown::Drawer => 600.0,
            Shown::Docked | Shown::Peeked => 1200.0,
        };
        cx.simulate_resize(size(px(width), px(SHORT)));
        if matches!(shown, Shown::Peeked) {
            peek(sidebar, cx);
        }
    }

    fn peek(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) {
        let time = Rc::new(Cell::new(Instant::now()));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| {
            this.peek = Peek::new(Rc::new(move || read.get()));
        });
        sidebar.update_in(cx, Sidebar::toggle);
        sidebar.update(cx, Sidebar::begin_peek);
        time.set(time.get() + PAST_THE_SLIDE);
    }

    fn covers(
        painted: Bounds<ScaledPixels>,
        wanted: Bounds<Pixels>,
        scale: f32,
    ) -> bool {
        let near = |a: ScaledPixels, b: Pixels| (a.0 - f32::from(b) * scale).abs() < DEVICE_PIXEL;
        let placed =
            near(painted.origin.x, wanted.origin.x) && near(painted.origin.y, wanted.origin.y);
        let sized = near(painted.size.width, wanted.size.width)
            && near(painted.size.height, wanted.size.height);
        placed && sized
    }

    fn opaque_at(
        selector: &'static str,
        cx: &mut VisualTestContext,
    ) -> Vec<Hsla> {
        let wanted = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, _| {
            let scale = window.scale_factor();
            let quads = window.painted_quads().into_iter();
            let here = quads.filter(|quad| covers(quad.bounds, wanted, scale));
            let fills = here.filter_map(|quad| quad.background.as_solid());
            fills.filter(|fill| fill.a >= 1.0).collect()
        })
    }

    fn scrolled_files(
        shown: Shown,
        cx: &mut TestAppContext,
    ) -> (Entity<Sidebar>, &mut VisualTestContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        show(shown, &sidebar, cx);
        cx.run_until_parked();
        sidebar.update(cx, |this, cx| {
            let offset = point(px(0.0), px(-ONE_ROW_DOWN));
            this.scrolls.files.set_offset(offset);
            cx.notify();
        });
        cx.run_until_parked();
        (sidebar, cx)
    }

    fn assert_filled(
        part: &'static str,
        cx: &mut VisualTestContext,
    ) {
        let fill = cx.update(|window, cx| floating_fill(&Theme::of(window, cx)));
        let found = opaque_at(part, cx);
        let same = |seen: &Hsla| (seen.l - fill.l).abs() < ROUNDING;
        assert!(found.iter().any(same), "{part}: {found:?}, wanted {fill:?}");
    }

    #[gpui::test]
    fn a_hidden_sidebar_paints_nothing_see_through_over_what_it_covers(cx: &mut TestAppContext) {
        let cases = [
            (Shown::Drawer, "sidebar-drawer"),
            (Shown::Peeked, "sidebar-peek-card"),
        ];
        for (shown, frame) in cases {
            let (_, cx) = scrolled_files(shown, &mut *cx);
            assert_filled(frame, cx);
            assert_filled("sticky-ancestors", cx);
        }
    }

    #[gpui::test]
    fn the_window_buttons_follow_the_header_wherever_it_is_drawn(cx: &mut TestAppContext) {
        for shown in [Shown::Docked, Shown::Drawer, Shown::Peeked] {
            let (_, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            show(shown, &sidebar, cx);
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
            let header = cx.debug_bounds("sidebar-header").expect("a header");
            let shift = cx.update(|window, cx| sidebar.read(cx).header_shift(window, cx));
            assert_eq!(shift, header.origin, "{shown:?}");
        }
    }

    #[gpui::test]
    fn a_docked_sidebar_lets_the_window_show_through(cx: &mut TestAppContext) {
        let (_, cx) = scrolled_files(Shown::Docked, cx);
        assert_eq!(opaque_at("sticky-ancestors", cx), Vec::new());
    }
}
