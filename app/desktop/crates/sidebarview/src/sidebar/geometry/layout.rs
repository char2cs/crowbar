mod floating;
pub(in crate::sidebar) mod geometry;

use gpui::prelude::FluentBuilder;
use gpui::{
    Context, Div, Entity, InteractiveElement, IntoElement, MouseButton, MouseDownEvent,
    ParentElement, Render, Stateful, StyleRefinement, Styled, Window, div, px,
};
use sidebar::DockSide;
use ui::{DraggedRow, HoverFill, Motion, Portal, Surface, Theme};

use crate::sidebar::Sidebar;
use crate::sidebar::geometry::layout::geometry::Geometry;
use crate::sidebar::geometry::scale::HANDLE_HIT;

const HOVER_LINE_ALPHA: f32 = 0.3;
const LINE_SPAN: f32 = 2.0;

impl Render for Sidebar {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.follow_space(cx);
        self.step_overview(window, cx);
        let container = Self::container_width(window);
        let geometry = Geometry::new(container, self.live_width(container), self.panel);
        let ground = Theme::of(window, cx).palette(Surface::Chrome).chrome_bg();
        let column = geometry
            .is_docked()
            .then(|| self.body((geometry.width, ground), window, cx));
        let content = self.content_box();
        let side_column = div().h_full().flex_none().children(column);
        let handle = self.handle(&geometry, window, cx);
        let row = div()
            .flex()
            .size_full()
            .when(self.drag.lifted.is_some(), Styled::cursor_grabbing)
            .on_mouse_move(cx.listener(Self::track_pointer))
            .on_drag_move::<DraggedRow>(cx.listener(Self::leave_tree));
        let row = match geometry.side {
            DockSide::Left => row.child(side_column).child(handle).child(content),
            DockSide::Right => row.child(content).child(handle).child(side_column),
        };
        let slides = self.wants_slide_frame(cx);
        if slides || self.peek.is_moving(Motion::of(cx)) {
            window.request_animation_frame();
        }
        let sidebar = cx.entity();
        let float = self.float_kind(&geometry);
        let docked = geometry.is_docked().then_some(geometry.side);
        let layers = self
            .floats(&geometry, cx)
            .then(|| floating_layers(sidebar, geometry).float(float));
        let row = row
            .child(Self::exit_listener(cx))
            .child(Self::release_listener(cx))
            .child(Self::grip_listener(cx))
            .children(layers);
        self.beside_rail(row, docked, (window, cx))
    }
}

fn floating_layers(
    sidebar: Entity<Sidebar>,
    geometry: Geometry,
) -> Portal {
    Portal::cover("sidebar-layers", move |window, cx| {
        sidebar.update(cx, |this, cx| this.layers(&geometry, window, cx))
    })
}

impl Sidebar {
    fn beside_rail(
        &self,
        row: Div,
        docked: Option<DockSide>,
        (window, cx): (&Window, &mut Context<'_, Self>),
    ) -> Div {
        let shift = docked.map_or(0.0, |side| self.shell_shift(side));
        let rail = docked.and_then(|side| self.rail(side, window, cx));
        let row = row.pl(px(shift.max(0.0))).pr(px((-shift).max(0.0)));
        div().relative().size_full().child(row).children(rail)
    }

    fn content_box(&self) -> Div {
        let filling = StyleRefinement::default().size_full();
        let content = self.content.clone().cached(filling);
        div()
            .debug_selector(|| "sidebar-content".into())
            .flex_1()
            .min_w_0()
            .h_full()
            .child(content)
    }

    fn float_kind(
        &self,
        geometry: &Geometry,
    ) -> ui::Float {
        if self.tree.files().dialog().is_some() || geometry.is_drawer() {
            return ui::Float::Modal;
        }
        if self.line_target().is_some() {
            return ui::Float::Drag;
        }
        ui::Float::Popover
    }

    fn floats(
        &self,
        geometry: &Geometry,
        cx: &Context<'_, Self>,
    ) -> bool {
        geometry.is_drawer()
            || self.peek.is_shown(Motion::of(cx))
            || self.tree.files().dialog().is_some()
            || self.line_target().is_some()
    }

    fn layers(
        &mut self,
        geometry: &Geometry,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        div()
            .relative()
            .size_full()
            .children(self.floating(geometry, window, cx))
            .children(self.file_dialog_layer(window, cx))
            .children(self.drop_line_layer(window, cx))
    }

    fn handle(
        &self,
        geometry: &Geometry,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Stateful<Div> {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let line = || {
            div()
                .absolute()
                .top_0()
                .h_full()
                .w(px(LINE_SPAN))
                .left(px(HANDLE_HIT / 2.0))
        };
        let hover = palette.border().opacity(HOVER_LINE_ALPHA);
        let held = self.resizing.is_some().then(|| line().bg(hover));
        let hit = div()
            .track_focus(&self.handle_focus)
            .on_key_down(cx.listener(Self::press_separator))
            .capture_any_mouse_down(|_, window, _| window.prevent_default())
            .on_mouse_down(MouseButton::Left, cx.listener(Self::press_handle))
            .absolute()
            .top_0()
            .h_full()
            .w(px(HANDLE_HIT))
            .left(px(-HANDLE_HIT / 2.0))
            .when(geometry.is_docked(), Styled::cursor_col_resize)
            .children(held);
        let hit =
            HoverFill::new("sidebar-separator", hover).apply_to_part(hit, line(), (window, cx));
        div()
            .id("sidebar-track")
            .relative()
            .flex_none()
            .h_full()
            .w(px(f32::from(u8::from(geometry.is_docked()))))
            .child(hit)
    }

    fn press_handle(
        &mut self,
        event: &MouseDownEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.click_count >= 2 {
            self.toggle_collapsed(cx);
            return;
        }
        self.begin_resize(event.position.x, window, cx);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use gpui::VisualTestContext;
    use sidebar::Visibility;

    use crate::test_support::prelude::*;

    use sidebar::DockSide;

    #[gpui::test]
    fn an_open_sidebar_in_a_wide_window_renders_docked(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        cx.run_until_parked();
        let width = sidebar.read_with(cx, |this, _| this.live_width(1200.0));
        assert_eq!(width, 294.0);
    }

    #[gpui::test]
    fn the_scrim_closes_a_drawer(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, Sidebar::dismiss_floating);
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.preferences().visibility),
            Visibility::Closed
        );
    }

    #[gpui::test]
    fn a_right_dock_renders_without_panicking(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| this.dock_to(DockSide::Right, cx));
        cx.run_until_parked();
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.preferences().side),
            DockSide::Right
        );
    }

    fn width_then_toggle(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> f32 {
        cx.run_until_parked();
        let content = cx.debug_bounds("sidebar-content").expect("content");
        sidebar.update_in(cx, Sidebar::toggle);
        f32::from(content.size.width)
    }

    #[gpui::test]
    fn only_a_docked_sidebar_takes_a_separator_line_out_of_the_content(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            let widths = [(); 2].map(|()| width_then_toggle(&sidebar, cx));
            assert_eq!(widths, [1200.0 - 294.0 - 1.0, 1200.0], "{side:?}");
        }
    }

    #[gpui::test]
    fn a_single_click_on_the_separator_starts_a_drag(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update_in(cx, |this, window, cx| {
            this.begin_resize(px(294.0), window, cx);
        });
        assert!(sidebar.read_with(cx, |this, _| this.resizing.is_some()));
    }

    #[gpui::test]
    fn a_narrow_window_lays_the_sidebar_over_its_whole_height_at_the_edge(cx: &mut TestAppContext) {
        let mut floating = crate::test_support::open_floating(cx, DemoShell::reference());
        floating
            .window
            .simulate_resize(gpui::size(px(600.0), px(800.0)));
        floating.window.run_until_parked();
        let drawer = floating
            .window
            .debug_bounds("sidebar-drawer")
            .unwrap_or_default();
        let placed = (
            f32::from(drawer.origin.x),
            f32::from(drawer.origin.y),
            f32::from(drawer.size.width),
            f32::from(drawer.size.height),
        );
        assert_eq!(placed, (0.0, 0.0, 294.0, 800.0));
    }
}
