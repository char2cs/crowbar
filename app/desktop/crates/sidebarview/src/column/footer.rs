mod icon_button;

pub(crate) use icon_button::IconButton;

use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, Context, Div, InteractiveElement, IntoElement, ParentElement, Pixels, Styled, div,
    px,
};
use sidebar::{Command, DockSide, Intent, Visibility};
use ui::IconName;

use crate::sidebar::RowAction;
use crate::sidebar::Sidebar;
use crate::sidebar::{FOOT_HEIGHT, SPACE_MD};

const GAP: Pixels = px(2.0);

pub(crate) fn foot_row(side: DockSide) -> Div {
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(GAP)
        .h(px(FOOT_HEIGHT))
        .px(SPACE_MD)
        .when(side == DockSide::Right, Styled::flex_row_reverse)
}

impl Sidebar {
    pub(crate) fn footer(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        foot_row(self.panel.side())
            .debug_selector(|| "sidebar-footer".into())
            .child(self.settings_button(cx))
            .child(Self::theme_button(cx))
            .child(div().flex_1())
            .child(self.toggle_button(cx))
            .into_any_element()
    }

    fn settings_button(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> IconButton {
        let action = RowAction::Intent(Intent::Send(Command::OpenSettings));
        IconButton::new("sidebar-settings", IconName::Gear)
            .tooltip("Settings")
            .focus(&self.settings_focus)
            .on_click(cx.listener(move |this, _, window, cx| {
                this.act(action.clone(), window, cx);
            }))
    }

    fn theme_button(cx: &mut Context<'_, Self>) -> IconButton {
        let action = RowAction::Intent(Intent::Send(Command::EditTheme));
        IconButton::new("sidebar-brush", IconName::PaintBrush)
            .tooltip("Edit Theme")
            .on_click(cx.listener(move |this, _, window, cx| {
                this.act(action.clone(), window, cx);
            }))
    }

    fn toggle_button(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> IconButton {
        let icon = match self.panel.side() {
            DockSide::Left => IconName::SidebarToggle,
            DockSide::Right => IconName::SidebarToggleRight,
        };
        let tooltip = match self.panel.visibility() {
            Visibility::Open => "Hide Sidebar",
            Visibility::Closed => "Show Sidebar",
        };
        IconButton::new("sidebar-toggle", icon)
            .tooltip(tooltip)
            .on_click(cx.listener(|this, _, window, cx| this.toggle(window, cx)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::Bounds;
    use sidebar::{DockSide, Visibility};

    use crate::sidebar::{ReadoutRoom, Sidebar};
    use crate::test_support::prelude::*;

    fn bounds(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) -> Bounds<gpui::Pixels> {
        cx.debug_bounds(selector).unwrap_or_default()
    }

    #[gpui::test]
    fn the_footer_mirrors_with_the_dock_side(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let cases = [(DockSide::Left, true), (DockSide::Right, false)];
        for (side, gear_first) in cases {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let gear = bounds(cx, "sidebar-settings");
            let brush = bounds(cx, "sidebar-brush");
            let toggle = bounds(cx, "sidebar-toggle");
            let order = (gear.left() < brush.left(), brush.left() < toggle.left());
            assert_eq!(order, (gear_first, gear_first), "{side:?}");
            let footer = bounds(cx, "sidebar-footer");
            let inset = (
                gear.left().min(toggle.left()) - footer.left(),
                footer.right() - gear.right().max(toggle.right()),
            );
            assert_eq!(inset, (px(8.0), px(8.0)), "{side:?}: both ends");
            let beside = (brush.left() - gear.left()).abs();
            assert_eq!(beside, px(30.0), "{side:?}: next to the gear");
            assert_eq!(gear.size, gpui::size(px(28.0), px(28.0)), "{side:?}");
            assert_eq!(brush.size, gear.size, "{side:?}");
        }
    }

    #[gpui::test]
    fn the_brush_asks_for_the_theme_editor(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::reference());
        let brush = bounds(cx, "sidebar-brush");
        cx.simulate_click(brush.center(), gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(recorder.sent(), vec![Command::EditTheme]);
    }

    #[gpui::test]
    fn the_footer_is_48px_high(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::reference());
        assert_eq!(bounds(cx, "sidebar-footer").size.height, px(48.0));
    }

    #[gpui::test]
    fn the_readout_room_sits_above_the_footer_only_when_reserved(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        assert_eq!(cx.debug_bounds("sidebar-readout-room"), None, "unused");
        sidebar.update(cx, |this, cx| {
            this.set_readout_room(ReadoutRoom::Reserved, cx);
        });
        cx.run_until_parked();
        let room = bounds(cx, "sidebar-readout-room");
        assert_eq!(room.size.height, px(40.0));
        assert_eq!(room.bottom(), bounds(cx, "sidebar-footer").top());
        sidebar.update(cx, |this, cx| {
            this.set_readout_room(ReadoutRoom::Unused, cx);
        });
        cx.run_until_parked();
        assert_eq!(cx.debug_bounds("sidebar-readout-room"), None, "given back");
    }

    #[gpui::test]
    fn the_toggle_closes_and_reopens_the_sidebar(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update_in(cx, Sidebar::toggle);
        assert!(sidebar.read_with(cx, |this, _| this.panel.visibility() == Visibility::Closed));
        sidebar.update_in(cx, Sidebar::toggle);
        assert!(sidebar.read_with(cx, |this, _| this.panel.visibility() == Visibility::Open));
    }
}
