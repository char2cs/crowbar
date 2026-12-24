use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, Div, ElementId, FontWeight, InteractiveElement, IntoElement, MouseButton,
    ParentElement, SharedString, Stateful, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Command, Host, HostTone, Intent};
use ui::{ClickTarget as _, Icon, IconName, Palette, Pose, Surface, Theme, radius};

use crate::column::overview::host::rail::host_icon::host_icon;
use crate::panels::washed_on_hover;
use crate::sidebar::{SCALED_SMALL, Sidebar, claim_press};

const GAP: f32 = 4.0;
const MARGIN_X: f32 = 8.0;
const MARGIN_Y: f32 = 3.0;
const PADDING_Y: f32 = 11.0;
const NAME_PADDING: f32 = 4.0;
const CHOSEN_INK: f32 = 0.1;
const OFFLINE: f32 = 0.55;
const GLYPH: (f32, f32) = (23.0, 7.0);

impl Sidebar {
    pub(super) fn host_tab(
        host: &Host,
        chosen: Pose,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let id = format!("rail-host-{}", host.id.as_str());
        let glyph = (px(GLYPH.0), px(GLYPH.1));
        let away = host.state.tone() == HostTone::Offline;
        let picked = host.id.clone();
        tab_shell(id.into(), chosen, palette)
            .when(away, |tab| tab.opacity(OFFLINE))
            .on_click(cx.listener(move |this, _, _, cx| this.enter_host(picked.clone(), cx)))
            .child(host_icon(host, glyph, palette))
            .child(tab_name(host.name.clone().into()))
            .into_any_element()
    }

    pub(super) fn add_host_tab(
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        tab_shell("rail-add-host".into(), Pose::Off, palette)
            .on_click(cx.listener(|this, _, window, cx| {
                this.close_overview(cx);
                this.apply(Intent::Send(Command::AddHost), window, cx);
            }))
            .child(Icon::new(IconName::Plus).size(px(GLYPH.0)))
            .child(tab_name("Add host".into()))
            .into_any_element()
    }
}

fn tab_shell(
    id: SharedString,
    chosen: Pose,
    palette: &Palette,
) -> Stateful<Div> {
    let ink = palette.foreground();
    let selector = id.clone();
    let tab = div()
        .id(ElementId::from(id))
        .debug_selector(move || selector.to_string())
        .flex()
        .flex_col()
        .flex_none()
        .items_center()
        .gap(px(GAP))
        .mx(px(MARGIN_X))
        .my(px(MARGIN_Y))
        .py(px(PADDING_Y))
        .rounded(radius::LG)
        .text_size(SCALED_SMALL)
        .font_weight(FontWeight::SEMIBOLD)
        .cursor_pointer()
        .on_mouse_down(MouseButton::Left, claim_press);
    let tab = tab.click_target();
    match chosen {
        Pose::On => tab.bg(ink.opacity(CHOSEN_INK)),
        Pose::Off => washed_on_hover(tab, palette),
    }
}

fn tab_name(name: SharedString) -> Div {
    div()
        .max_w_full()
        .px(px(NAME_PADDING))
        .truncate()
        .child(name)
}

#[cfg(test)]
mod tests {
    use gpui::px;

    use crate::test_support::prelude::*;
    use crate::test_support::press;

    #[gpui::test]
    fn the_tabs_stack_in_host_order_with_add_host_last(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        let tabs = ["rail-host-local", "rail-host-devbox", "rail-add-host"]
            .map(|tab| cx.debug_bounds(tab).expect(tab));
        assert!(tabs[0].bottom() <= tabs[1].top() && tabs[1].bottom() <= tabs[2].top());
        for tab in tabs {
            assert_eq!(tab.size.width, px(94.0), "8px margins");
        }
    }
}
