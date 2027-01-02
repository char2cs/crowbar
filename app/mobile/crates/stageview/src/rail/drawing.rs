use gpui::{
    AnyElement, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Stateful, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use sidebar::Host;
use stage::STRIP_WIDTH;
use ui::{PartState, Pose, ReadPart, Readable as _, Surface, Theme, radius, touch_wash};

use crate::rail::holdless::holdless;
use crate::rail::rail_button::RailButton;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;

const EDGE: f32 = 8.0;
const NAME: f32 = 12.0;
const MOST_OF_A_NAME: f32 = 1.15;

impl StageView {
    pub(crate) fn rail(
        &self,
        push: f32,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Div {
        let theme = Theme::of(window, cx);
        let safe = self.safe_area(window);
        let buttons = self.rail_buttons().iter().copied();
        let opening = buttons.filter(|button| *button != RailButton::AddHost);
        let opening = opening.map(|button| self.rail_button(button, window, cx));
        div()
            .debug_selector(|| "rail".into())
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(push - STRIP_WIDTH) - safe.left)
            .w(px(STRIP_WIDTH) + safe.left)
            .pl(safe.left)
            .flex()
            .flex_col()
            .pt(safe.top + px(EDGE))
            .pb(safe.bottom.max(px(EDGE)))
            .font_family(theme.ui_family())
            .text_color(theme.palette(Surface::Chrome).foreground())
            .child(self.host_list(window, cx))
            .children(opening)
    }

    fn host_list(
        &self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Stateful<Div> {
        let hosts = self.hosts().hosts.iter();
        let hosts = hosts.map(|host| self.host(host, window, cx));
        let buttons = self.rail_buttons().iter().copied();
        let adding = buttons.filter(|button| *button == RailButton::AddHost);
        let adding = adding.map(|button| self.rail_button(button, window, cx));
        div()
            .id("rail-hosts")
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .overflow_y_scroll()
            .children(hosts)
            .children(adding)
    }

    fn host(
        &self,
        host: &Host,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let chosen = Pose::from(self.hosts().chosen.as_ref() == Some(&host.id));
        let picked = host.id.clone();
        let pick = cx.listener(move |_, _, _, cx| cx.emit(StageEvent::Host(picked.clone())));
        let id = format!("host-{}", host.id.as_str());
        let selected = (chosen == Pose::On).then_some(PartState::Selected);
        let part = ReadPart::button(id, host.name.clone()).in_state(selected);
        pressable(self.faces().host(host, chosen, &palette), window, cx)
            .readable(part)
            .on_click(pick)
            .child(holdless())
            .child(self.host_frames().note(host.id.clone()))
            .into_any_element()
    }

    fn rail_button(
        &self,
        button: RailButton,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let face = self.faces().button(button.id(), button.face(), &palette);
        let part = ReadPart::button(button.id(), button.face().1);
        let press = cx.listener(move |_, _, _, cx| cx.emit(StageEvent::Rail(button)));
        pressable(face, window, cx)
            .readable(part)
            .on_click(press)
            .into_any_element()
    }
}

fn pressable(
    face: Stateful<Div>,
    window: &Window,
    cx: &Context<'_, StageView>,
) -> Stateful<Div> {
    const REACH: f32 = 44.0;
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Chrome);
    face.relative()
        .text_size(px(NAME * theme.ui_scale().min(MOST_OF_A_NAME)))
        .min_h(px(REACH))
        .child(touch_wash(palette.accent(), radius::LG))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::HostId;
    use stage::Page;

    use super::*;
    use crate::test_support::opened::{between, open, open_between};

    #[gpui::test]
    fn the_strip_lists_the_hosts_and_tells_which_was_pressed(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(402.0)));
        assert!(opened.window.debug_bounds("rail").is_none(), "away at rest");
        opened.change(|view, _, cx| {
            view.offer(vec![RailButton::AddHost, RailButton::Settings], cx);
        });
        opened.change(|view, window, cx| view.open_strip(window, cx));
        opened.wait(std::time::Duration::from_secs(5));
        let [studio, laptop, add, settings] =
            ["studio", "laptop", "rail-add-host", "rail-settings"].map(|id| opened.bounds(id));
        let tops = [studio, laptop, add, settings].map(|bounds| bounds.top());
        assert!(tops.is_sorted(), "{tops:?}");
        assert!(studio.size.height >= px(44.0));
        let mark = opened.bounds("On");
        assert!(laptop.contains(&mark.origin), "the chosen host is marked");
        assert!(opened.window.debug_bounds("rail-theme").is_none());
        opened.press("studio");
        opened.press("rail-settings");
        let want = [
            StageEvent::Host(HostId::from("studio")),
            StageEvent::Rail(RailButton::Settings),
        ];
        assert_eq!(opened.heard(), want);
    }

    #[gpui::test]
    fn the_pane_keeps_its_size_when_the_strip_pushes_it(cx: &mut TestAppContext) {
        for width in [402.0, 1210.0] {
            let mut opened = open(cx, (Page::Thread, px(width)));
            let before = opened.bounds("page-thread");
            opened.change(|view, window, cx| view.open_strip(window, cx));
            opened.wait(std::time::Duration::from_secs(5));
            let after = opened.bounds("page-thread");
            assert_eq!(after.size, before.size, "at {width}");
            assert_eq!(after.left() - before.left(), px(STRIP_WIDTH), "at {width}");
        }
    }

    #[gpui::test]
    fn the_hosts_stand_beside_what_lies_left_of_them(cx: &mut TestAppContext) {
        let mut opened = open_between(cx, (Page::Thread, px(874.0)), between(59.0, 59.0));
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        let (rail, studio) = (opened.bounds("rail"), opened.bounds("studio"));
        assert_eq!((rail.left(), rail.right()), (px(0.0), px(147.0)));
        assert!(studio.left() >= px(59.0), "{studio:?}");
        assert_eq!(opened.bounds("page-threads").left(), rail.right());
    }
}
