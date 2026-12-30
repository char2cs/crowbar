use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, MouseButton, StatefulInteractiveElement,
    Window,
};
use sidebar::{Command, Host, Intent};
use ui::{IconName, Pose, Surface, Theme};

use crate::column::overview::host::rail::rail_face::RailFace;
use crate::sidebar::{Sidebar, claim_press};

const ADD_HOST: &str = "rail-add-host";

impl Sidebar {
    pub(super) fn host_tab(
        host: &Host,
        chosen: Pose,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let picked = host.id.clone();
        RailFace::new(palette)
            .host(host, chosen)
            .on_mouse_down(MouseButton::Left, claim_press)
            .on_click(cx.listener(move |this, _, _, cx| this.enter_host(picked.clone(), cx)))
            .into_any_element()
    }

    pub(super) fn add_host_tab(
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        RailFace::new(palette)
            .button(ADD_HOST, (IconName::Plus, "Add host"))
            .on_mouse_down(MouseButton::Left, claim_press)
            .on_click(cx.listener(|this, _, window, cx| {
                this.close_overview(cx);
                this.apply(Intent::Send(Command::AddHost), window, cx);
            }))
            .into_any_element()
    }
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
