use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Command, Intent};
use ui::{IconButton, IconName, Pose};

use crate::column::footer::foot_row;
use crate::sidebar::Sidebar;

const CHIP_GAP: f32 = 2.0;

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
        foot_row(self.panel.side())
            .debug_selector(|| "sidebar-host-bar".into())
            .child(Self::add_host_button(cx))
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
    use sidebar::{DockSide, HostId};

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

    fn still(cx: &mut VisualTestContext) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    }

    #[gpui::test]
    fn the_host_bar_replaces_the_footer_while_the_list_is_open(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        assert_eq!(bar_and_footer(cx), (false, true), "(bar, footer)");
        press(cx, "space-button");
        assert_eq!(bar_and_footer(cx), (true, false), "listing");
        let bar = cx.debug_bounds("sidebar-host-bar").expect("the bar");
        assert_eq!(bar.size.height, px(48.0));
        press(cx, "space-button");
        assert_eq!(bar_and_footer(cx), (false, true), "closed");
    }

    #[gpui::test]
    fn the_host_bar_mirrors_with_the_dock_side(cx: &mut TestAppContext) {
        let cases = [(DockSide::Left, true), (DockSide::Right, false)];
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        for (side, add_first) in cases {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let bar = cx.debug_bounds("sidebar-host-bar").expect("the bar");
            let add = cx.debug_bounds("host-add").expect("add host");
            let first = cx.debug_bounds("host-chip-local").expect("a chip");
            let next = cx.debug_bounds("host-chip-devbox").expect("a chip");
            assert_eq!(add.left() < first.left(), add_first, "{side:?}");
            assert!(first.left() < next.left(), "{side:?}: chips keep order");
            let start = add.left().min(first.left()) - bar.left();
            let edge = (add.left() - bar.left()).min(bar.right() - add.right());
            assert_eq!((start, edge), (px(8.0), px(8.0)), "{side:?}: insets");
            assert_eq!(add.top() - bar.top(), px(10.0), "{side:?}: no border");
        }
    }

    #[gpui::test]
    fn picking_a_host_selects_it(cx: &mut TestAppContext) {
        let cases = [("host-chip-devbox", "devbox"), ("host-chip-local", "local")];
        for (chip, host) in cases {
            let (recorder, _, cx) = open(&mut *cx, DemoShell::rich());
            still(cx);
            press(cx, "space-button");
            press(cx, chip);
            let picked = Command::SelectHost(HostId::from(host));
            assert_eq!(recorder.sent(), vec![picked], "{chip}");
        }
    }

    #[gpui::test]
    fn add_host_asks_for_pairing(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::reference());
        still(cx);
        press(cx, "space-button");
        press(cx, "host-add");
        assert_eq!(recorder.sent(), vec![Command::AddHost]);
    }

    #[gpui::test]
    fn an_offline_host_offers_retry(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::showing_down_host());
        still(cx);
        press(cx, "space-button");
        press(cx, "overview-retry");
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
