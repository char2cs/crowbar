pub(crate) mod chip;
pub(crate) mod switcher;

use gpui::{AnyElement, Context, IntoElement, ParentElement, Styled, Window, div, px};

use ui::FittedText;

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::{HEADER, grown};

pub(crate) const HOSTS: (&str, &str) = ("hosts", "Hosts, theme and settings");
pub(crate) const BACK: &str = "Back";
const SWITCHER: f32 = 66.0;
const FADE: f32 = 2.2;
const TITLE: (f32, f32) = (21.0, 25.0);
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
        let title = self.small_title(look);
        let words = div().absolute().inset_0().opacity(self.stand.words);
        let header = div()
            .absolute()
            .left(px(self.stand.insets.left))
            .right(px(self.stand.insets.right))
            .top(px(self.stand.insets.top))
            .h(px(grown(HEADER, look)))
            .opacity(shown)
            .child(self.room_of_the_button())
            .child(words.children(title).children(spaces));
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
            .left(px(frame.x - self.stand.insets.left))
            .top(px(frame.y - self.stand.insets.top))
            .w(px(frame.width))
            .h(px(frame.height));
        self.sights.note(room, sight)
    }

    fn small_title(
        &mut self,
        look: &Look,
    ) -> Option<AnyElement> {
        let (level, seen) = self.stand.titled();
        let row = self.standing_at(level)?.clone();
        let spot = self.spot(level)?;
        let scrolled = -f32::from(self.scrolls.get(&spot)?.offset().y);
        let shown = ((scrolled - TITLE_FROM) / TITLE_OVER).clamp(0.0, 1.0) * seen;
        let row = self.shelf.row(&spot.space, &row)?;
        let name = row.shown_label().to_owned();
        let name = FittedText::line(name, TITLE, (grown(HEADER, look), look.scale));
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
            .text_center()
            .child(name.w_full());
        (shown > 0.0).then(|| title.into_any_element())
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use ui::Motion;

    use std::time::Duration;

    use sheet::Phase;

    use crate::look::Look;
    use crate::look::turns::Turns;
    use crate::test_support::screen::Screen;
    use crate::view::draw::header::chip::PILL;
    use crate::view::event::Event;

    fn pill(screen: &mut Screen<'_>) -> f32 {
        screen.cx.update(|window, _| {
            let tall = PILL * window.scale_factor();
            let quads = window.painted_quads().into_iter();
            let pills = quads.filter(|quad| (quad.bounds.size.height.as_f32() - tall).abs() < 0.5);
            let fills = pills.filter_map(|quad| quad.background.as_solid());
            fills.map(|fill| fill.a).fold(0.0, f32::max)
        })
    }

    #[gpui::test]
    fn the_words_are_as_faint_as_the_page_says(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let whole = pill(&mut screen);
        assert!(whole > 0.0);
        for words in [1.0, 0.5, 0.0] {
            screen
                .view
                .update(screen.cx, |view, _| view.stand.words = words);
            screen.draw();
            assert!((pill(&mut screen) - words * whole).abs() < 0.01, "{words}");
        }
    }

    fn has_a_title(screen: &mut Screen<'_>) -> bool {
        screen.view.update_in(screen.cx, |view, window, cx| {
            let turns = Turns::new(view.rotation, view.clock.now(), Motion::of(cx));
            let look = Look::of(window, cx, turns);
            let spot = view.spot(1).expect("the folder");
            view.scrolls[&spot].set_offset(point(px(0.0), px(-100.0)));
            view.small_title(&look).is_some()
        })
    }

    #[gpui::test]
    fn the_name_of_a_folder_is_gone_at_half_of_the_way(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home ideas");
        screen.stand_at(1);
        assert!(has_a_title(&mut screen));
        for (left, want) in [(300.0, false), (201.0, false), (100.0, true)] {
            screen.stand_between((0, 0.0), (1, left));
            assert_eq!(has_a_title(&mut screen), want, "{left}");
        }
    }

    fn opened(screen: &Screen<'_>) -> Option<u16> {
        let told = screen.told.borrow();
        told.iter().rev().find_map(|event| match event {
            Event::OpenLevel { level } => Some(*level),
            _ => None,
        })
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
        assert_eq!(opened(&screen), Some(1));
        screen.wait(Duration::from_millis(60));
        assert_eq!(opened(&screen), Some(0));
    }

    fn at_text_scale(
        screen: &mut Screen<'_>,
        scale: f32,
    ) {
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * scale)));
        screen.refresh();
    }

    #[gpui::test]
    fn the_header_grows_with_the_text_and_keeps_the_lists_below_it(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        for (scale, header, chip) in [(1.0, 56.0, 44.0), (3.0, 168.0, 132.0)] {
            at_text_scale(&mut screen, scale);
            let space = screen.element("space home").frame;
            let row = screen.element("row home crowbar").frame;
            assert_eq!(space.size.height, px(chip), "at {scale}");
            assert!(row.top() >= px(header), "at {scale}: {row:?}");
        }
    }
}
