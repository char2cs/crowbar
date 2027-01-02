use std::rc::Rc;

use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement, Pixels, SharedString,
    StatefulInteractiveElement, Styled, TextRun, Window, div, font, px,
};
use ui::PartState;

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::fade::Fade;
use crate::view::draw::fade::edge::Edge;
use crate::view::draw::fade::faded::Faded;
use crate::view::draw::header::SWITCHER;
use crate::view::draw::header::chip::{
    CHIP, Chip, NAME, NAME_ROOM, SHADE_ROOM, in_a_row, picture, pill,
};
use crate::view::draw::{HEADER, grown};

const END: f32 = 8.0;
const CHIP_FROM: f32 = 18.0;
const NAME_WIDEST: f32 = 190.0;
const FADES: &[Fade] = &[
    Fade {
        edge: Edge::Left,
        deep: 26.0,
    },
    Fade {
        edge: Edge::Right,
        deep: 40.0,
    },
];

impl View {
    pub(super) fn switcher(
        &self,
        look: &Look,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let position = self.spaces.position(self.clock.now());
        let spaces = self.shelf.spaces().iter();
        let named = spaces.map(|space| (space.clone(), named(&space.name, look, window)));
        let widest = self.widest_name(look);
        let named = named.map(|(space, wide)| (space, wide.min(widest)));
        let middle = self.width() / 2.0 - SWITCHER;
        let chips = Rc::new(in_a_row(named.collect(), (position, middle)));
        let row = div()
            .relative()
            .size_full()
            .overflow_x_hidden()
            .child(pill(&chips, look))
            .children(chips.iter().map(|chip| self.chip(chip, look, cx)));
        let pictured = look.clone();
        let faded = Faded::new(row, FADES, move |along| {
            picture(&chips, &along, &pictured).into_any_element()
        });
        div()
            .absolute()
            .left(px(SWITCHER))
            .right(px(END))
            .top(px(grown(HEADER - CHIP, look) / 2.0 - SHADE_ROOM))
            .h(px(grown(CHIP, look) + 2.0 * SHADE_ROOM))
            .opacity((1.0 - self.stand.depth() * 2.0).max(0.0))
            .child(faded)
            .into_any_element()
    }

    fn widest_name(
        &self,
        look: &Look,
    ) -> f32 {
        if !look.is_huge() {
            return NAME_WIDEST;
        }
        self.width() - 2.0 * (SWITCHER + CHIP_FROM) - CHIP
    }

    fn chip(
        &self,
        chip: &Chip,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let space = &chip.space;
        let id = space.id.clone();
        let is_chosen = self.shelf.active().is_some_and(|one| one.id == space.id);
        let drawn = chip
            .drawn(look)
            .id(SharedString::from(space.id.as_str().to_owned()))
            .on_click(cx.listener(move |view, _, _, cx| view.open_space(&id, cx)));
        let sight = Sight::button(space.name.clone(), Thing::Space(space.id.clone()))
            .in_state(is_chosen.then_some(PartState::Selected));
        self.sights.note(drawn, sight).into_any_element()
    }
}

fn named(
    name: &str,
    look: &Look,
    window: &Window,
) -> f32 {
    let run = TextRun {
        len: name.len(),
        font: font(look.heading),
        color: look.ink(),
        background_color: None,
        underline: None,
        strikethrough: None,
    };
    let size: Pixels = Look::size(NAME).to_pixels(window.rem_size());
    let text = SharedString::from(name.to_owned());
    let line = window.text_system().shape_line(text, size, &[run], None);
    (f32::from(line.width) + NAME_ROOM).ceil()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use stage::Gesture;
    use ui::testing::shadow_cuts;
    use ui::{Theme, ThemeMode};

    use super::*;
    use crate::test_support::screen::{Screen, WIDTH};
    use crate::test_support::shell::{Shell, project};
    use crate::view::draw::finder::field::FIELD;
    use crate::view::draw::header::chip::PILL;

    #[gpui::test]
    fn in_the_dark_the_chosen_space_and_the_search_are_raised_off_the_page(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::at_home(cx);
        screen.cx.update(|_, cx| {
            let dark = Theme::app(cx).with_mode(ThemeMode::Dark);
            dark.install(cx);
        });
        screen.draw();
        assert_eq!(screen.raised(), [PILL], "the chosen space");
        screen.pull_search();
        assert_eq!(screen.raised(), [FIELD], "the search field");
    }

    #[gpui::test]
    fn the_shadow_of_the_chosen_space_and_of_the_search_runs_out(cx: &mut TestAppContext) {
        let spaces = ["home", "work", "play"].map(|name| (project("here", name), Vec::new()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        let cuts = |screen: &mut Screen<'_>| {
            let mut cuts = screen.cx.update(|window, _| shadow_cuts(window));
            cuts.dedup();
            cuts
        };
        assert_eq!(cuts(&mut screen), [px(0.0)], "the chosen space");
        on_the_way(&mut screen, 0.4);
        assert_eq!(cuts(&mut screen), [px(0.0)], "between two spaces");
        screen.pull_search();
        assert_eq!(cuts(&mut screen), [px(0.0)], "the search field");
    }

    #[gpui::test]
    fn the_name_follows_the_finger_to_the_next_space(cx: &mut TestAppContext) {
        let spaces = ["home", "work", "play"].map(|name| (project("here", name), Vec::new()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        let wide = |screen: &mut Screen<'_>| {
            ["home", "work", "play"]
                .map(|id| screen.element(&format!("space {id}")).frame.size.width > px(CHIP))
        };
        assert_eq!(wide(&mut screen), [true, false, false]);
        screen.view.update(screen.cx, |view, cx| {
            view.begin(Gesture::NextSpace, cx);
            view.follow(gpui::point(px(-80.0), px(0.0)), cx);
            view.follow(gpui::point(px(-201.0), px(0.0)), cx);
            assert!((view.spaces.position(view.clock.now()) - 0.5).abs() < 0.01);
        });
        screen.draw();
        assert_eq!(wide(&mut screen), [true, true, false]);
        let states = screen.element("space home").states;
        assert_eq!(states, [PartState::Selected]);
    }

    fn on_the_way(
        screen: &mut Screen<'_>,
        share: f32,
    ) {
        screen.view.update(screen.cx, |view, cx| {
            view.begin(Gesture::NextSpace, cx);
            view.follow(gpui::point(px(-WIDTH * share), px(0.0)), cx);
        });
        screen.draw();
    }

    #[gpui::test]
    fn the_chosen_space_stands_in_the_middle_and_the_row_slides_under_it(cx: &mut TestAppContext) {
        let spaces = ["home", "work", "play"].map(|name| (project("here", name), Vec::new()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        let frames = |screen: &mut Screen<'_>| {
            ["home", "work", "play"].map(|id| screen.element(&format!("space {id}")).frame)
        };
        let [home, work, play] = frames(&mut screen);
        assert!((f32::from(home.center().x) - WIDTH / 2.0).abs() < 0.1);
        assert_eq!(work.left() - home.right(), px(4.0));
        assert_eq!(play.left() - work.left(), px(CHIP + 4.0));
        for share in [0.2, 0.4, 0.6] {
            on_the_way(&mut screen, share);
            let position = screen
                .view
                .read_with(screen.cx, |view, _| view.spaces.position(view.clock.now()));
            let [home, work, _] = frames(&mut screen).map(|frame| f32::from(frame.center().x));
            let middle = home * (1.0 - position) + work * position;
            assert!((middle - WIDTH / 2.0).abs() < 1.0, "{share}: {middle}");
        }
    }

    #[gpui::test]
    fn a_long_name_wraps_within_its_chip_only_at_an_accessibility_size(cx: &mut TestAppContext) {
        let name = "Harbour warehouse prices";
        let mut screen = Screen::open(cx, Shell::new(vec![(project("here", name), Vec::new())]));
        for (size, wide) in [(17.0, 234.0), (23.0, 234.0), (28.0, 234.0), (53.0, 234.0)] {
            let rem = px(16.0 * size / 17.0);
            screen.cx.update(|window, _| window.set_rem_size(rem));
            screen.refresh();
            let chip = screen.element(&format!("space {name}")).frame;
            assert!(
                (f32::from(chip.size.width) - wide).abs() < 1.0,
                "{size}: {chip:?}"
            );
            let end = px(WIDTH - SWITCHER);
            assert!(chip.right() <= end, "{size}: {chip:?}");
        }
        screen.cx.simulate_resize(gpui::size(px(320.0), px(700.0)));
        screen
            .view
            .update(screen.cx, |view, _| view.stand.levels[0].width = 320.0);
        screen.draw();
        let chip = screen.element(&format!("space {name}")).frame;
        assert!(chip.right() <= px(320.0 - SWITCHER), "{chip:?}");
        assert!(chip.left() >= px(SWITCHER), "{chip:?}");
    }
}
