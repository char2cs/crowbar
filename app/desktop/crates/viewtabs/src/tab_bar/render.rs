mod lights_clip;

use std::ops::Range;
use std::time::Instant;

use gpui::{
    AnyElement, App, Bounds, Context, InteractiveElement, IntoElement, MouseButton, ParentElement,
    Pixels, Point, Render, StatefulInteractiveElement, Styled, Window, canvas, div, px,
};
use layout::{DragSubject, TabId};
use ui::{DraggedRow, IconButton, IconName, Motion, Surface, Theme};

use crate::event::Event;
use crate::gesture::TabDrop;
use crate::span::Span;
use crate::strip_metrics::{
    BODY_HEIGHT, BODY_TOP, FLARE_BLEED, LEAD_TOGGLE_GAP, LIGHTS_CLIP, ROW_HEIGHT, TABS_TAIL,
    TRAIL_TOGGLE_GAP,
};
use crate::tab_bar::TabBar;
use crate::tab_bar::pointer::follow_pointer;
use crate::tab_bar::render::lights_clip::LightsClip;
use crate::tab_bar::sidebar_state::SidebarState;
use crate::tab_bar::window_grip;

const DROP_LINE_INSET: f32 = 4.0;
const DROP_LINE_WIDTH: f32 = 2.0;

pub(crate) fn menu_action(
    tab: TabId,
    cx: &Context<'_, TabBar>,
) -> impl Fn(Point<Pixels>, &mut Window, &mut App) + 'static {
    let view = cx.entity();
    move |at, _, cx| {
        view.update(cx, |_, cx| cx.emit(Event::Menu { tab, at }));
    }
}

impl Render for TabBar {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (now, motion) = ((self.clock)(), Motion::of(cx));
        self.aim_fades((now, motion));
        self.scroll_strip();
        self.follow_merge((now, motion));
        if self.is_animating(now, motion) {
            window.request_animation_frame();
        }
        let view = cx.entity();
        let pointer = view.clone();
        div()
            .id("tab-bar")
            .relative()
            .w_full()
            .h(px(ROW_HEIGHT))
            .overflow_hidden()
            .child(
                canvas(
                    move |bounds, window, cx: &mut App| {
                        view.update(cx, |this, cx| this.measured(bounds, window, cx));
                    },
                    move |_, (), window, cx| follow_pointer(&pointer, window, cx),
                )
                .absolute()
                .size_full(),
            )
            .child(self.row((now, motion), window.scale_factor(), cx))
            .children(self.ghost((now, motion)))
            .children(self.drop_line(now, motion, cx))
            .on_mouse_up(MouseButton::Left, cx.listener(Self::released))
            .on_mouse_up_out(MouseButton::Left, cx.listener(Self::released))
            .on_drag_move::<DragSubject>(cx.listener(Self::drag_over))
            .on_drop::<DragSubject>(cx.listener(Self::dropped))
            .on_drag_move::<DraggedRow>(cx.listener(Self::row_over))
            .on_drop::<DraggedRow>(cx.listener(Self::row_dropped))
    }
}

impl TabBar {
    fn row(
        &self,
        at: (Instant, Motion),
        scale: f32,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (left, right) = self.sidebar.padding();
        let beside = || div().flex().flex_none().items_center();
        let lead = (self.sidebar == SidebarState::ClosedLeft).then(|| {
            beside()
                .mr(px(LEAD_TOGGLE_GAP))
                .child(Self::toggle(SidebarState::ClosedLeft, cx))
        });
        let trail = (self.sidebar == SidebarState::ClosedRight).then(|| {
            beside()
                .ml(px(TRAIL_TOGGLE_GAP))
                .child(Self::toggle(SidebarState::ClosedRight, cx))
        });
        div()
            .flex()
            .size_full()
            .pl(px(left.max(0.0)))
            .pr(px(right.max(0.0)))
            .children(lead)
            .child(self.clear_of_lights(self.scroller(at, scale, cx)))
            .children(trail)
            .child(window_grip())
    }

    fn clear_of_lights(
        &self,
        tabs: impl IntoElement,
    ) -> AnyElement {
        match self.sidebar {
            SidebarState::OpenRight => LightsClip::new(px(LIGHTS_CLIP), tabs).into_any_element(),
            SidebarState::Open | SidebarState::ClosedLeft | SidebarState::ClosedRight => {
                tabs.into_any_element()
            },
        }
    }

    fn measured(
        &mut self,
        row: Bounds<Pixels>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let was = (self.row.size.width, self.scroll.offset());
        self.row = row;
        self.reveal_active();
        if was != (row.size.width, self.scroll.offset()) {
            cx.defer_in(window, |_, _, cx| cx.notify());
        }
    }

    fn is_animating(
        &self,
        now: Instant,
        motion: Motion,
    ) -> bool {
        self.fading((now, motion))
            || self
                .merge
                .is_some_and(|merge| merge.is_running((now, motion)))
            || self
                .drag
                .as_ref()
                .is_some_and(|drag| drag.is_sliding(now, motion))
            || self
                .settle
                .as_ref()
                .is_some_and(|settle| settle.is_running(now, motion))
            || self
                .incoming
                .as_ref()
                .is_some_and(|incoming| incoming.is_moving(now, motion))
            || self
                .gap
                .as_ref()
                .is_some_and(|gap| gap.is_sliding(now, motion))
    }

    fn scroller(
        &self,
        (now, motion): (Instant, Motion),
        scale: f32,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let spans = self.slot_spans();
        let built = self.built_slots(&spans);
        let (lead, tail) = unbuilt_widths(&spans, &built, scale);
        let slots: Vec<AnyElement> = self
            .tabs
            .iter()
            .enumerate()
            .zip(&spans)
            .skip(built.start)
            .take(built.len())
            .map(|((index, tab), span)| {
                let dx = self.shift(index, tab.id, (now, motion));
                self.slot(index, (span.on_device_pixels(scale), dx), cx)
            })
            .collect();
        div()
            .id("tab-scroller")
            .flex()
            .min_w_0()
            .h_full()
            .ml(px(self.sidebar.padding().0.min(0.0) - FLARE_BLEED))
            .mr(px(self.sidebar.padding().1.min(0.0) - TABS_TAIL))
            .px(px(FLARE_BLEED))
            .overflow_x_scroll()
            .track_scroll(&self.scroll)
            .children(spacer(lead))
            .children(slots)
            .children(spacer(tail))
    }

    fn toggle(
        side: SidebarState,
        cx: &mut Context<'_, Self>,
    ) -> IconButton {
        let icon = match side {
            SidebarState::ClosedRight => IconName::SidebarToggleRight,
            SidebarState::Open | SidebarState::OpenRight | SidebarState::ClosedLeft => {
                IconName::SidebarToggle
            },
        };
        IconButton::new("sidebar-toggle", icon)
            .tooltip("Show Sidebar")
            .on_click(cx.listener(|_, _, _, cx| cx.emit(Event::ToggleSidebar)))
    }

    fn drop_line(
        &self,
        now: Instant,
        motion: Motion,
        cx: &App,
    ) -> Option<AnyElement> {
        let incoming = self.incoming.as_ref()?;
        let TabDrop::Reorder(_) = incoming.drop else {
            return None;
        };
        let palette = Theme::of(cx).palette(Surface::Chrome);
        let x = incoming.line_x(now, motion)
            + f32::from(self.scroll.offset().x)
            + f32::from(self.strip_left() - self.row.origin.x);
        let last = f32::from(self.row.size.width) - DROP_LINE_WIDTH;
        let left = (x - DROP_LINE_WIDTH / 2.0).min(last).max(0.0);
        Some(
            div()
                .debug_selector(|| "tab-drop-line".into())
                .absolute()
                .left(px(left))
                .top(px(BODY_TOP + DROP_LINE_INSET))
                .w(px(DROP_LINE_WIDTH))
                .h(px(BODY_HEIGHT - 2.0 * DROP_LINE_INSET))
                .rounded_full()
                .bg(palette.sidebar_drop_line())
                .into_any_element(),
        )
    }

    fn scroll_strip(&mut self) {
        self.reveal_active();
        self.scroll_for_drag();
        self.keep_scroll_in_range();
    }

    fn scroll_for_drag(&self) {
        let Some(drag) = &self.drag else {
            return;
        };
        let step = self.edge_step(drag.pointer);
        if step != 0.0 {
            let mut offset = self.scroll.offset();
            offset.x -= px(step);
            self.scroll.set_offset(offset);
        }
    }
}

fn unbuilt_widths(
    spans: &[Span],
    built: &Range<usize>,
    scale: f32,
) -> (f32, f32) {
    let snapped = |index: usize| spans.get(index).map(|span| span.on_device_pixels(scale));
    let Some(last) = built.len().checked_sub(1).map(|len| built.start + len) else {
        return (0.0, 0.0);
    };
    let (Some(first), Some(last), Some(end)) = (
        snapped(built.start),
        snapped(last),
        spans.len().checked_sub(1).and_then(snapped),
    ) else {
        return (0.0, 0.0);
    };
    (first.x, end.end() - last.end())
}

fn spacer(width: f32) -> Option<gpui::Div> {
    (width > 0.0).then(|| div().flex_none().w(px(width)).h_full())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::TabId;

    use crate::event::Event;
    use crate::tab_bar::sidebar_state::SidebarState;
    #[cfg(target_os = "macos")]
    use crate::test_support::open_pushed;
    use crate::test_support::{open, view};

    #[gpui::test]
    fn right_clicking_a_view_tab_asks_for_its_menu_and_nothing_else(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let (bar, cx, events) = (harness.bar, harness.cx, harness.events);
        let at = gpui::point(gpui::px(-3.0 + 240.0 + 100.0), gpui::px(21.0));
        let none = gpui::Modifiers::none();
        cx.simulate_mouse_down(at, gpui::MouseButton::Right, none);
        cx.simulate_mouse_up(at, gpui::MouseButton::Right, none);
        cx.run_until_parked();
        let asked = Event::Menu { tab: TabId(2), at };
        assert_eq!(events.borrow().as_slice(), &[asked]);
        assert!(bar.read_with(cx, |bar, _| bar.press.is_none()), "no press");
    }

    #[gpui::test]
    fn a_chat_of_a_view_held_over_the_strip_slides_the_tabs_after_its_gap_by_the_joined_width(
        cx: &mut TestAppContext
    ) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b", "c"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.simulate_resize(gpui::size(gpui::px(611.0), gpui::px(400.0)));
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        cx.run_until_parked();
        let subject = layout::DragSubject::Pane(protocol::PaneId::new("c").expect("id"));
        let over_tab_two = gpui::point(gpui::px(-3.0 + 250.0), gpui::px(21.0));
        bar.update(cx, |bar, cx| {
            bar.hover_at((over_tab_two, Some(&subject)), cx);
        });
        let shifts = bar.read_with(cx, |bar, cx| {
            let at = ((bar.clock)(), ui::Motion::of(cx));
            [bar.shift(0, TabId(1), at), bar.shift(1, TabId(2), at)]
        });
        assert_eq!(shifts, [0.0, 200.0], "tab two makes room for a third");
        let off_the_strip = gpui::point(gpui::px(300.0), gpui::px(200.0));
        bar.update(cx, |bar, cx| {
            bar.hover_at((off_the_strip, Some(&subject)), cx);
        });
        let shifts = bar.read_with(cx, |bar, cx| {
            let at = ((bar.clock)(), ui::Motion::of(cx));
            [bar.shift(0, TabId(1), at), bar.shift(1, TabId(2), at)]
        });
        assert_eq!(shifts, [0.0, 0.0], "the gap closes off the strip");
    }

    #[gpui::test]
    fn the_drop_line_shows_whole_at_either_flush_end_of_the_strip(cx: &mut TestAppContext) {
        let filled = crate::strip_metrics::LIGHTS_PADDING + 477.0;
        let cases = [
            (SidebarState::Open, 900.0, 2.0),
            (SidebarState::OpenRight, filled, filled - 3.0),
        ];
        for (state, width, x) in cases {
            let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
            let (bar, cx) = (harness.bar, harness.cx);
            cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
            cx.simulate_resize(gpui::size(gpui::px(width), gpui::px(400.0)));
            bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
            cx.run_until_parked();
            let at = gpui::point(gpui::px(x), gpui::px(21.0));
            bar.update(cx, |bar, cx| bar.hover_at((at, None), cx));
            cx.run_until_parked();
            let line = cx.debug_bounds("tab-drop-line").expect("a drop line");
            let (left, right) = (f32::from(line.left()), f32::from(line.right()));
            assert!(left >= 0.0 && right <= width, "{state:?}: {left}..{right}");
            assert_eq!(right - left, 2.0, "{state:?}");
        }
    }

    #[cfg(target_os = "macos")]
    #[gpui::test]
    fn a_right_docked_strip_pushed_aside_takes_no_press_under_the_traffic_lights(
        cx: &mut TestAppContext
    ) {
        let cases = [(40.0, false), (150.0, true)];
        for (x, pressed) in cases {
            let harness = open_pushed(&mut *cx, vec![view(1, &["a"]), view(2, &["b"])], -110.0);
            let (bar, cx) = (harness.bar, harness.cx);
            bar.update(cx, |bar, cx| bar.set_sidebar(SidebarState::OpenRight, cx));
            cx.run_until_parked();
            let at = gpui::point(gpui::px(x), gpui::px(21.0));
            cx.simulate_mouse_down(at, gpui::MouseButton::Left, gpui::Modifiers::none());
            let taken = bar.read_with(cx, |bar, _| bar.press.is_some());
            assert_eq!(taken, pressed, "at {x}");
        }
    }

    #[gpui::test]
    fn the_show_sidebar_button_follows_the_last_tab(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let cases = [
            (SidebarState::ClosedLeft, -14.0 - 28.0),
            (SidebarState::ClosedRight, 240.0 + 12.0),
        ];
        for (state, from_slot) in cases {
            bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
            cx.run_until_parked();
            let slot = cx.debug_bounds("tab-slot-0").expect("slot");
            let toggle = cx.debug_bounds("sidebar-toggle").expect("toggle");
            assert_eq!(
                toggle.left() - slot.left(),
                gpui::px(from_slot),
                "{state:?}"
            );
        }
    }

    fn icon_widths_within(
        window: &gpui::Window,
        area: gpui::Bounds<gpui::Pixels>,
    ) -> Vec<f32> {
        let scale = window.scale_factor();
        let logical = |value: gpui::ScaledPixels| gpui::px(value.as_f32() / scale);
        let sprites = window.rendered_scene().monochrome_sprites.iter();
        let placed = sprites.map(|sprite| sprite.bounds);
        let at = |x, y| gpui::point(logical(x), logical(y));
        let inside = placed.filter(|bounds| area.contains(&at(bounds.origin.x, bounds.origin.y)));
        let widths = inside.map(|bounds| f32::from(logical(bounds.size.width)));
        widths.collect()
    }

    #[gpui::test]
    fn the_show_sidebar_button_draws_the_footer_s_icon_at_its_size(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        bar.update(cx, |bar, cx| bar.set_sidebar(SidebarState::ClosedLeft, cx));
        cx.run_until_parked();
        let toggle = cx.debug_bounds("sidebar-toggle").expect("toggle");
        let drawn = cx.update(|window, _| icon_widths_within(window, toggle));
        assert_eq!(drawn, [16.0], "{toggle:?}");
        assert_eq!(toggle.size, gpui::size(gpui::px(28.0), gpui::px(28.0)));
    }
}
