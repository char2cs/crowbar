mod host_picker;
mod sliding_faces;
mod space_button;
mod space_marks;

pub(crate) use host_picker::host_icon;

use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, Context, Hsla, InteractiveElement, IntoElement, MouseButton, ParentElement, Styled,
    Window, WindowControlArea, div, px,
};
use sidebar::{DockSide, Host};
use ui::{Surface, Theme};

use crate::column::header::host_picker::host_picker;
use crate::sidebar::Sidebar;
use crate::sidebar::{HEADER_HEIGHT, TRAFFIC_LIGHT_INSET};

const GAP: f32 = 2.0;
const PADDING: f32 = 8.0;

impl Sidebar {
    pub(crate) fn header(
        &mut self,
        ground: Hsla,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let side = self.panel.side();
        let picker = self.host_choice(ground, cx);
        div()
            .debug_selector(|| "sidebar-header".into())
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(px(HEADER_HEIGHT))
            .w_full()
            .overflow_hidden()
            .window_control_area(WindowControlArea::Drag)
            .on_mouse_down(MouseButton::Left, ui::drag_window)
            .pl(px(leading_padding(side)))
            .pr(px(PADDING))
            .when(side == DockSide::Right, Styled::flex_row_reverse)
            .child(self.space_button(cx))
            .child(div().flex().flex_1().justify_center().children(picker))
            .child(self.space_marks(window, cx))
            .into_any_element()
    }

    fn host_choice(
        &self,
        ground: Hsla,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let hosts = self.data.hosts();
        let current = self.current_host(&hosts)?;
        if hosts.len() < 2 {
            return None;
        }
        let palette = &Theme::of(cx).palette(Surface::Chrome).on_ground(ground);
        let picker = host_picker(&hosts, &current, palette, &Self::row_handler(cx));
        let held = div()
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .child(picker);
        Some(held.into_any_element())
    }

    fn current_host(
        &self,
        hosts: &[Host],
    ) -> Option<Host> {
        let shown = self.data.shown_host()?;
        hosts.iter().find(|host| host.id == shown).cloned()
    }
}

fn leading_padding(side: DockSide) -> f32 {
    match side {
        DockSide::Left => TRAFFIC_LIGHT_INSET,
        DockSide::Right => PADDING,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Modifiers, Pixels, VisualTestContext};
    use sidebar::DockSide;

    use super::leading_padding;
    use crate::sidebar::TRAFFIC_LIGHT_INSET;
    use crate::test_support::prelude::*;

    fn bounds(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).expect(selector)
    }

    #[gpui::test]
    fn the_header_is_44px(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        assert_eq!(bounds(cx, "sidebar-header").size.height, px(44.0));
    }

    #[gpui::test]
    fn the_space_button_sits_on_the_outer_side(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let header = bounds(cx, "sidebar-header");
            let button = bounds(cx, "space-button");
            let mark = bounds(cx, "space-quick-website");
            let inset = match side {
                DockSide::Left => button.left() - header.left(),
                DockSide::Right => header.right() - button.right(),
            };
            assert_eq!(inset, px(leading_padding_or_edge(side)), "{side:?}");
            assert_eq!(
                button.left() < mark.left(),
                side == DockSide::Left,
                "{side:?}: {button:?} against {mark:?}"
            );
        }
    }

    fn leading_padding_or_edge(side: DockSide) -> f32 {
        match side {
            DockSide::Left => leading_padding(side),
            DockSide::Right => 8.0,
        }
    }

    #[test]
    fn only_a_left_dock_leaves_room_for_the_traffic_lights() {
        let cases = [
            (DockSide::Left, TRAFFIC_LIGHT_INSET),
            (DockSide::Right, 8.0),
        ];
        for (side, padding) in cases {
            assert_eq!(leading_padding(side), padding, "{side:?}");
        }
    }

    #[gpui::test]
    fn clicking_another_spaces_mark_selects_it(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        assert!(
            cx.debug_bounds("space-quick-inv").is_none(),
            "not the current one"
        );
        let mark = bounds(cx, "space-quick-website");
        cx.simulate_click(mark.center(), Modifiers::none());
        cx.run_until_parked();
        let picked = Command::SelectProject(ProjectId::from("website"));
        assert_eq!(recorder.sent(), vec![picked]);
    }

    #[gpui::test]
    fn the_current_host_is_the_one_of_the_active_space(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let name = sidebar.read_with(cx, |this, _| {
            let hosts = this.data.hosts();
            this.current_host(&hosts).map(|host| host.name)
        });
        assert!(name.is_some());
    }

    #[gpui::test]
    fn the_picker_names_a_down_host_that_lists_no_space(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::showing_down_host());
        let name = sidebar.read_with(cx, |this, _| {
            let hosts = this.data.hosts();
            this.current_host(&hosts).map(|host| host.name)
        });
        assert_eq!(name.as_deref(), Some("devbox"));
    }

    #[gpui::test]
    fn a_single_host_shows_no_picker(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let picker = sidebar.update(cx, |this, cx| this.host_choice(gpui::black(), cx));
        assert!(picker.is_none());
    }
}
