pub(crate) mod chip;
pub(crate) mod switcher;

use gpui::{AnyElement, Context, IntoElement, ParentElement, Styled, Window, div, px};

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::HEADER;

pub(crate) const HOSTS: (&str, &str) = ("hosts", "Hosts, theme and settings");
pub(crate) const BACK: &str = "Back";
const SWITCHER: f32 = 66.0;
const FADE: f32 = 2.2;
const TITLE: f32 = 21.0;
const TITLE_FROM: f32 = 26.0;
const TITLE_OVER: f32 = 22.0;

impl View {
    pub(crate) fn header(
        &mut self,
        look: &Look,
        window: &mut Window,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let shown = self.share_of_the_header();
        if shown <= 0.0 {
            return None;
        }
        let depth = self.stand.depth();
        let spaces = (depth < 0.5).then(|| self.switcher(look, window, cx));
        let title = (depth >= 0.5).then(|| self.small_title(look)).flatten();
        let header = div()
            .absolute()
            .left_0()
            .right_0()
            .top(px(self.stand.insets.top))
            .h(px(HEADER))
            .opacity(shown)
            .child(self.room_of_the_button())
            .children(title)
            .children(spaces);
        Some(header.into_any_element())
    }

    pub(crate) fn share_of_the_header(&self) -> f32 {
        let sought = self.finder.slide.position(self.clock.now()).max(0.0);
        (1.0 - sought * FADE).clamp(0.0, 1.0)
    }

    fn room_of_the_button(&self) -> gpui::Div {
        let is_home = self.stand.depth() < 0.5;
        let hosts = Sight::button(HOSTS.1, Thing::Other(HOSTS.0.to_owned()));
        let hosts = is_home.then_some(hosts);
        let sight = hosts.unwrap_or_else(|| Sight::button(BACK, Thing::Back));
        let frame = self.stand.leading;
        let room = div()
            .absolute()
            .left(px(frame.x))
            .top(px(frame.y - self.stand.insets.top))
            .w(px(frame.width))
            .h(px(frame.height));
        self.sights.note(room, sight)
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

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use std::time::Duration;

    use sheet::Phase;

    use crate::test_support::screen::Screen;
    use crate::view::event::Event;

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
