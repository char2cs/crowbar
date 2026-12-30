pub(crate) mod chip;
pub(crate) mod switcher;

use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, prelude::FluentBuilder as _, px,
};
use ui::{Icon, IconName};

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::carry::door::Door;
use crate::view::draw::HEADER;
use crate::view::event::Event;

const SLOT: f32 = 44.0;
const SIDE: f32 = 14.0;
const SWITCHER: f32 = 66.0;
const HOSTS: f32 = 21.0;
const BACK: f32 = 20.0;
const FADE: f32 = 2.2;
const TITLE: f32 = 21.0;
const TITLE_FROM: f32 = 26.0;
const TITLE_OVER: f32 = 22.0;
const TAKES: f32 = 1.12;

impl View {
    pub(crate) fn header(
        &mut self,
        look: &Look,
        window: &mut Window,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let sought = self.finder.slide.position(self.clock.now()).max(0.0);
        let shown = 1.0 - sought * FADE;
        if shown <= 0.0 {
            return None;
        }
        let depth = self.stand.depth();
        let spaces = (depth < 0.5).then(|| self.switcher(look, window, cx));
        let title = (depth >= 0.5).then(|| self.small_title(look)).flatten();
        let hosts = (depth < 0.5).then(|| self.hosts_button(look, cx).opacity(1.0 - depth));
        let slot = hosts.unwrap_or_else(|| self.back_button(look, cx).opacity(depth));
        let header = div()
            .absolute()
            .left_0()
            .right_0()
            .top(px(self.stand.insets.top))
            .h(px(HEADER))
            .opacity(shown)
            .child(slot)
            .children(title)
            .children(spaces);
        Some(header.into_any_element())
    }

    fn hosts_button(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> gpui::Stateful<gpui::Div> {
        let icon = Icon::new(IconName::SidebarToggle).size(px(HOSTS));
        let button = slot("hosts", look)
            .on_click(cx.listener(|_, _, _, cx| cx.emit(Event::OpenHosts)))
            .child(icon.color(look.ink()));
        let sight = Sight::button(
            "Hosts, theme and settings",
            Thing::Other("hosts".to_owned()),
        );
        self.sights.note(button, sight)
    }

    fn back_button(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> gpui::Stateful<gpui::Div> {
        let aim = self
            .carried
            .as_ref()
            .and_then(|carried| carried.aim.as_ref());
        let takes = aim.is_some_and(|aim| aim.door == Some(Door::Back));
        let taking = takes.then(|| (TAKES, look.palette.primary_foreground()));
        let (grown, color) = taking.unwrap_or_else(|| (1.0, look.ink()));
        let button = slot("back", look)
            .when(takes, |button| button.bg(look.palette.pane_accent()))
            .on_click(cx.listener(|view, _, _, cx| view.go_back(cx)))
            .child(
                Icon::new(IconName::CaretLeft)
                    .size(px(BACK * grown))
                    .color(color),
            );
        self.sights.note(button, Sight::button("Back", Thing::Back))
    }

    fn small_title(
        &mut self,
        look: &Look,
    ) -> Option<AnyElement> {
        let spot = self.spot(self.stand.level)?;
        let row = self.standing_in()?.clone();
        let scrolled = -f32::from(self.scrolls.get(&spot)?.offset().y);
        let shown = ((scrolled - TITLE_FROM) / TITLE_OVER).clamp(0.0, 1.0);
        let row = self.shelf.row(&spot.space, &row)?;
        let title = div()
            .absolute()
            .left(px(SWITCHER))
            .right(px(SWITCHER))
            .h_full()
            .flex()
            .items_center()
            .justify_center()
            .opacity(shown)
            .font_family(look.heading)
            .text_size(Look::size(TITLE))
            .child(div().truncate().child(row.shown_label().to_owned()));
        (shown > 0.0).then(|| title.into_any_element())
    }
}

fn slot(
    id: &'static str,
    look: &Look,
) -> gpui::Stateful<gpui::Div> {
    let pressed = look.pressed();
    div()
        .id(id)
        .absolute()
        .left(px(SIDE))
        .top(px((HEADER - SLOT) / 2.0))
        .size(px(SLOT))
        .flex()
        .items_center()
        .justify_center()
        .rounded_full()
        .active(move |style| style.bg(pressed))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use std::time::Duration;

    use sheet::Phase;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_hosts_are_opened_from_home_and_a_page_has_the_way_back(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("hosts");
        assert_eq!(screen.last(), Some(Event::OpenHosts));
        screen.press("row home ideas");
        assert!(
            !screen
                .elements()
                .iter()
                .any(|element| element.id == "hosts")
        );
        screen.press("back");
        assert_eq!(screen.last(), Some(Event::OpenLevel { level: 0 }));
    }

    #[gpui::test]
    fn a_row_that_rests_on_the_way_back_goes_there(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home ideas");
        let (row, back) = (
            screen.part_of("row home game", 0.5),
            screen.part_of("back", 0.5),
        );
        screen.carry("row home game", row, Phase::Began);
        screen.carry("row home game", back, Phase::Moved);
        screen.wait(Duration::from_millis(600));
        assert_eq!(screen.last(), Some(Event::OpenLevel { level: 1 }));
        screen.wait(Duration::from_millis(60));
        assert_eq!(screen.last(), Some(Event::OpenLevel { level: 0 }));
    }
}
