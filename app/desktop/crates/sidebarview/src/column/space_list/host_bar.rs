use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Command, Intent};
use ui::{IconName, Pose, Surface, Theme};

use crate::column::footer::IconButton;
use crate::sidebar::{FOOT_HEIGHT, Sidebar};

const GAP: f32 = 4.0;
const CHIP_GAP: f32 = 2.0;
const PADDING: f32 = 8.0;

impl Sidebar {
    pub(crate) fn host_bar(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let shown = self.data.shown_host();
        let hosts = self.data.hosts();
        let chips: Vec<AnyElement> = hosts
            .iter()
            .map(|host| {
                let chosen = Pose::from(shown.as_ref() == Some(&host.id));
                self.host_chip((host, chosen), window, cx)
            })
            .collect();
        let line = Theme::of(cx)
            .palette(Surface::Chrome)
            .sidebar_element_hover();
        div()
            .debug_selector(|| "sidebar-host-bar".into())
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(px(FOOT_HEIGHT))
            .px(px(PADDING))
            .border_t_1()
            .border_color(line)
            .child(
                div()
                    .id("host-chips")
                    .flex()
                    .flex_1()
                    .min_w_0()
                    .gap(px(CHIP_GAP))
                    .overflow_x_scroll()
                    .children(chips),
            )
            .child(Self::add_host_button(cx))
            .into_any_element()
    }

    fn add_host_button(cx: &mut Context<'_, Self>) -> IconButton {
        IconButton::new("host-add", IconName::Plus)
            .tooltip("Add host")
            .on_click(cx.listener(|this, _, window, cx| {
                this.apply(Intent::Send(Command::AddHost), window, cx);
            }))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{VisualTestContext, px};
    use sidebar::HostId;

    use crate::test_support::prelude::*;
    use crate::test_support::press;

    const REVEAL: Duration = Duration::from_millis(360);

    fn width(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> f32 {
        f32::from(cx.debug_bounds(selector).expect(selector).size.width)
    }

    fn bar_and_footer(cx: &mut VisualTestContext) -> (bool, bool) {
        let bar = cx.debug_bounds("sidebar-host-bar").is_some();
        (bar, cx.debug_bounds("sidebar-footer").is_some())
    }

    #[gpui::test]
    fn the_host_bar_replaces_the_footer_while_the_list_is_open(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        assert_eq!(bar_and_footer(cx), (false, true), "(bar, footer)");
        press(cx, "space-button");
        assert_eq!(bar_and_footer(cx), (true, false), "listing");
        let bar = cx.debug_bounds("sidebar-host-bar").expect("the bar");
        assert_eq!(bar.size.height, px(48.0));
        press(cx, "space-button");
        assert_eq!(bar_and_footer(cx), (false, true), "closed");
    }

    #[gpui::test]
    fn picking_a_host_selects_it(cx: &mut TestAppContext) {
        let cases = [("host-chip-devbox", "devbox"), ("host-chip-local", "local")];
        for (chip, host) in cases {
            let (recorder, _, cx) = open(&mut *cx, DemoShell::rich());
            press(cx, "space-button");
            press(cx, chip);
            let picked = Command::SelectHost(HostId::from(host));
            assert_eq!(recorder.sent(), vec![picked], "{chip}");
        }
    }

    #[gpui::test]
    fn add_host_asks_for_pairing(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::reference());
        press(cx, "space-button");
        press(cx, "host-add");
        assert_eq!(recorder.sent(), vec![Command::AddHost]);
    }

    #[gpui::test]
    fn an_offline_host_offers_retry(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::showing_down_host());
        press(cx, "space-button");
        press(cx, "space-list-retry");
        let retried = Command::RetryHost(HostId::from("devbox"));
        assert_eq!(recorder.sent(), vec![retried]);
    }

    #[gpui::test]
    fn only_the_selected_chip_reveals_its_name(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::on_down_host());
        let reading = Rc::new(Cell::new(Instant::now()));
        let seen = Rc::clone(&reading);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || seen.get()));
        press(cx, "space-button");
        reading.set(reading.get() + REVEAL);
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert!(width(cx, "host-name-devbox") > 0.0);
        assert_eq!(width(cx, "host-name-local"), 0.0);
    }
}
