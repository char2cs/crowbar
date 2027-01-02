pub(crate) mod fade;
pub(crate) mod finder;
pub(crate) mod header;
pub(crate) mod levels;
pub(crate) mod pages;
pub(crate) mod rowset;
pub(crate) mod working;

use gpui::{
    AnyElement, App, Context, InteractiveElement, IntoElement, ParentElement, Render, SharedString,
    Styled, Window, div,
};
use ui::Motion;
use ui::PartRole;

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::look::turns::Turns;
use crate::view::View;

pub(crate) const HEADER: f32 = 56.0;

pub(crate) fn grown(
    least: f32,
    look: &Look,
) -> f32 {
    least * look.scale.max(1.0)
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.aim(cx);
        self.finish_return(cx);
        let is_pulled = self.scroll_the_edge();
        let turns = Turns::new(self.rotation, self.clock.now(), Motion::of(cx));
        let look = Look::of(window, cx, turns);
        let levels = self.levels(&look, cx);
        let header = self.header(&look, window, cx);
        let finder = self.finder(&look, cx);
        if is_pulled || self.is_moving(cx) {
            window.request_animation_frame();
        }
        div()
            .id("threads")
            .relative()
            .size_full()
            .overflow_hidden()
            .font_family(look.text)
            .text_color(look.ink())
            .child(self.sights.begin())
            .children(levels)
            .children(header)
            .children(finder)
            .child(Self::turning(look.turns.clone(), cx))
    }
}

impl View {
    #[must_use]
    pub fn is_moving(
        &self,
        cx: &App,
    ) -> bool {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let slides = self.spaces.is_moving(now) || self.finder.slide.is_moving(now);
        let slips = self.rosters.values().any(|one| one.is_moving(now, motion));
        let parts = self
            .parting()
            .is_some_and(|parting| parting.is_moving(now, motion));
        slides || slips || parts || self.is_draining()
    }

    fn scroll_the_edge(&mut self) -> bool {
        let pull = self.pull();
        let spot = self.spot(self.stand.level);
        let scroll = spot.and_then(|spot| self.scrolls.get(&spot));
        let Some((pull, scroll)) = pull.zip(scroll) else {
            return false;
        };
        let was = scroll.offset();
        let y = (was.y - pull).clamp(-scroll.max_offset().y, gpui::Pixels::ZERO);
        scroll.set_offset(gpui::point(was.x, y));
        y != was.y
    }
}

pub(crate) fn heading(
    label: impl Into<SharedString>,
    id: String,
) -> Sight {
    Sight::new(label, PartRole::Heading, Thing::Other(id))
}

pub(crate) fn words(
    label: impl Into<SharedString>,
    id: String,
) -> Sight {
    Sight::new(label, PartRole::Text, Thing::Other(id))
}

pub(crate) fn nothing() -> AnyElement {
    div().into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use sheet::Insets;
    use ui::PartRole;

    use crate::test_support::rows::home;
    use crate::test_support::screen::{Screen, WIDTH};
    use crate::test_support::shell::{Shell, project};
    use crate::view::draw::header::HOSTS;

    #[gpui::test]
    fn everything_on_the_screen_tells_what_it_is_and_where(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let shown = screen.elements();
        assert!(shown.len() > 4);
        for element in shown {
            assert!(!element.label.is_empty(), "{element:?}");
            let frame = element.frame;
            let is_inside = frame.left() >= px(0.0) && frame.right() <= px(WIDTH);
            assert!(is_inside, "{element:?}");
            let is_for_a_finger = element.role != PartRole::Button || frame.size.height >= px(44.0);
            assert!(is_for_a_finger, "{element:?}");
        }
    }

    const SCREENS: [(f32, Insets); 2] = [
        (
            466.0,
            Insets {
                top: 0.0,
                left: 0.0,
                bottom: 34.0,
                right: 84.0,
            },
        ),
        (
            874.0,
            Insets {
                top: 0.0,
                left: 59.0,
                bottom: 21.0,
                right: 59.0,
            },
        ),
    ];

    fn stands_between(
        screen: &mut Screen<'_>,
        level: u16,
        (width, insets): (f32, Insets),
    ) {
        screen.stand_on(level, (width, insets));
        let shown = screen.elements();
        assert!(shown.len() > 2);
        for element in shown {
            let frame = element.frame;
            let ends = (frame.left(), frame.right());
            let is_inside = ends.0 >= px(insets.left) && ends.1 <= px(width - insets.right);
            assert!(is_inside, "on {width}: {element:?}");
        }
    }

    #[gpui::test]
    fn everything_stands_between_the_sides(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        for on in SCREENS {
            stands_between(&mut screen, 0, on);
        }
        screen.press("row home ideas");
        for on in SCREENS {
            stands_between(&mut screen, 1, on);
        }
        screen.stand_at(0);
        screen.pull_search();
        for on in SCREENS {
            stands_between(&mut screen, 0, on);
        }
    }

    #[gpui::test]
    fn the_next_space_waits_right_beside_the_one_shown(cx: &mut TestAppContext) {
        let spaces = [("here", "home"), ("there", "away")];
        let spaces = spaces.map(|(id, name)| (project(id, name), home()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        for (width, insets) in SCREENS {
            screen.stand_on(0, (width, insets));
            let across = screen.view.read_with(screen.cx, |view, _| view.width());
            assert_eq!(across, width - insets.left - insets.right);
        }
    }

    #[gpui::test]
    fn the_button_of_the_header_is_told_where_it_stands(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        for (width, insets) in SCREENS {
            screen.stand_on(0, (width, insets));
            let mut shown = screen.elements().into_iter();
            let button = shown.find(|element| element.label == HOSTS.1);
            let left = button.map(|button| button.frame.left());
            assert_eq!(left, Some(px(insets.left + 12.0)));
        }
    }
}
