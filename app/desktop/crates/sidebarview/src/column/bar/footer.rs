use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, Context, Div, InteractiveElement, IntoElement, ParentElement, Pixels, Styled,
    Window, div, px,
};
use sidebar::{Command, DockSide, Intent, Visibility};
use ui::{Icon, IconButton, IconName, Surface, Theme, radius};

use crate::column::overview::{BUTTON_GLYPH, Opener, host_icon};

use crate::sidebar::RowAction;
use crate::sidebar::Sidebar;
use crate::sidebar::{FOOT_HEIGHT, ICON_LARGE, SPACE_MD};

const GAP: Pixels = px(2.0);
const DOT_SIZE: f32 = 6.0;
const DOT_RIGHT: f32 = -2.0;
const DOT_TOP: f32 = -1.0;

fn review_dot(fill: gpui::Hsla) -> Div {
    div()
        .debug_selector(|| "sidebar-settings-review".into())
        .absolute()
        .right(px(DOT_RIGHT))
        .top(px(DOT_TOP))
        .size(px(DOT_SIZE))
        .rounded(radius::FULL)
        .bg(fill)
}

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
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let row = foot_row(self.panel.side()).debug_selector(|| "sidebar-footer".into());
        if !self.scope.is_window_wide() {
            let row = row.child(div().flex_1()).child(self.toggle_button(cx));
            return row.into_any_element();
        }
        let row = row
            .child(self.settings_button(window, cx))
            .child(self.host_button(window, cx))
            .child(div().flex_1())
            .child(Self::theme_button(cx))
            .child(self.toggle_button(cx));
        self.over_footer(row, window, cx)
    }

    fn host_button(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> IconButton {
        let button = IconButton::new("sidebar-hosts", IconName::Desktop)
            .tooltip("Hosts")
            .on_click(cx.listener(|this, _, window, cx| {
                this.open_by_press(Opener::Rail, window, cx);
            }));
        let shown = self.data.shown_host();
        let mut hosts = self.data.hosts().into_iter();
        let Some(host) = hosts.find(|host| Some(&host.id) == shown.as_ref()) else {
            return button;
        };
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let selector = format!("host-glyph-{}", host.id.as_str());
        let glyph = host_icon(&host, BUTTON_GLYPH, palette);
        button.glyph(
            glyph
                .debug_selector(move || selector)
                .text_color(palette.muted_foreground()),
        )
    }

    fn settings_button(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> IconButton {
        let action = RowAction::Intent(Intent::Send(Command::OpenSettings));
        let button = IconButton::new("sidebar-settings", IconName::Gear)
            .tooltip("Settings")
            .focus(&self.settings_focus)
            .on_click(cx.listener(move |this, _, window, cx| {
                this.act(action.clone(), window, cx);
            }));
        if !self.data.awaits_review() {
            return button;
        }
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        button.glyph(
            div()
                .relative()
                .flex_none()
                .size(ICON_LARGE)
                .text_color(palette.muted_foreground())
                .child(Icon::new(IconName::Gear).size(ICON_LARGE))
                .child(review_dot(palette.warning())),
        )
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
    use crate::test_support::press;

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
            let order = ["settings", "hosts", "brush", "toggle"]
                .map(|name| bounds(cx, selector(name)).left());
            let ascending = order.windows(2).all(|pair| pair[0] < pair[1]);
            let descending = order.windows(2).all(|pair| pair[0] > pair[1]);
            assert_eq!(
                (ascending, descending),
                (gear_first, !gear_first),
                "{side:?}"
            );
            let footer = bounds(cx, "sidebar-footer");
            let gear = bounds(cx, "sidebar-settings");
            let toggle = bounds(cx, "sidebar-toggle");
            let inset = (
                gear.left().min(toggle.left()) - footer.left(),
                footer.right() - gear.right().max(toggle.right()),
            );
            assert_eq!(inset, (px(8.0), px(8.0)), "{side:?}: both ends");
            let hosts = apart(cx, "sidebar-hosts", "sidebar-settings");
            let brush = apart(cx, "sidebar-brush", "sidebar-toggle");
            assert_eq!((hosts, brush), (px(30.0), px(30.0)), "{side:?}");
            let button = bounds(cx, "sidebar-hosts");
            assert_eq!(button.size, gear.size, "{side:?}");
        }
    }

    fn apart(
        cx: &mut gpui::VisualTestContext,
        one: &'static str,
        other: &'static str,
    ) -> gpui::Pixels {
        (bounds(cx, one).left() - bounds(cx, other).left()).abs()
    }

    fn selector(name: &str) -> &'static str {
        match name {
            "settings" => "sidebar-settings",
            "hosts" => "sidebar-hosts",
            "brush" => "sidebar-brush",
            _ => "sidebar-toggle",
        }
    }

    #[gpui::test]
    fn the_footer_gives_way_to_new_space_while_the_view_is_open(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        assert_eq!(cx.debug_bounds("overview-new"), None);
        press(cx, "space-button");
        let footer = bounds(cx, "sidebar-footer");
        let new = bounds(cx, "overview-new");
        assert!(new.top() >= footer.top() && new.bottom() <= footer.bottom());
        let gear = bounds(cx, "sidebar-settings").center();
        assert!(new.contains(&gear));
        cx.simulate_click(gear, gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(recorder.sent(), vec![], "the gear under it takes nothing");
        assert!(sidebar.read_with(cx, |this, _| this.space.is_some()));
        assert_eq!(cx.debug_bounds("overview-new"), None);
    }

    #[gpui::test]
    fn a_chat_footer_keeps_only_the_toggle(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open_chat(cx, DemoShell::rich());
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        let shown = ["settings", "hosts", "brush", "toggle"]
            .map(|name| cx.debug_bounds(selector(name)).is_some());
        assert_eq!(shown, [false, false, false, true]);
        assert_eq!(bounds(cx, "sidebar-footer").size.height, px(48.0));
        press(cx, "sidebar-toggle");
        assert!(sidebar.read_with(cx, |this, _| this.panel.visibility() == Visibility::Closed));
    }

    #[gpui::test]
    fn the_host_button_shows_the_shown_host(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        assert!(cx.debug_bounds("host-glyph-local").is_some());
        recorder.show_host("devbox");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert!(cx.debug_bounds("host-glyph-devbox").is_some());
        assert_eq!(cx.debug_bounds("host-glyph-local"), None);
    }

    #[gpui::test]
    fn the_host_button_opens_with_the_keyboard_in_the_view(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "sidebar-hosts");
        assert!(sidebar.read_with(cx, |this, _| this.is_overview_open()));
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(!sidebar.read_with(cx, |this, _| this.is_overview_open()));
    }

    #[gpui::test]
    fn the_gear_wears_a_dot_only_while_an_extension_awaits_review(cx: &mut TestAppContext) {
        let cases = [
            (DemoShell::reference(), false),
            (DemoShell::awaiting_review(), true),
        ];
        for (data, dotted) in cases {
            let (_, _, cx) = open(cx, data);
            assert_eq!(cx.debug_bounds("sidebar-settings-review").is_some(), dotted);
            assert!(cx.debug_bounds("sidebar-settings").is_some());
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
        cx.update(|window, _| window.set_rem_size(px(25.6)));
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        let larger = bounds(cx, "sidebar-readout-room").size.height;
        assert_eq!(f32::from(larger).round(), 64.0, "with the text");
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
