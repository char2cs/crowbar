use gpui::{
    AnyElement, Context, Div, InteractiveElement, IntoElement, ParentElement, Pixels, SharedString,
    StatefulInteractiveElement, Styled, TextRun, Window, div, font, px,
};
use ui::PartState;
use ui::shadow;

use crate::look::Look;
use crate::look::along::along;
use crate::look::face::GLYPH;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::look::tile::tile;
use crate::view::View;
use crate::view::draw::header::SWITCHER;
use crate::view::draw::header::chip::Chip;
use crate::view::draw::{HEADER, grown};

const END: f32 = 8.0;
const CHIP: f32 = 44.0;
const GAP: f32 = 4.0;
const EDGE: f32 = 4.0;
pub(super) const PILL: f32 = 40.0;
const PILL_TOP: f32 = 2.0;
const PILL_CORNER: f32 = 14.0;
const PILL_SHADE: f32 = 0.15;
const NAME: f32 = 23.0;
const NAME_WIDEST: f32 = 190.0;
const NAME_END: f32 = 15.0;

impl View {
    pub(super) fn switcher(
        &self,
        look: &Look,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let position = self.spaces.position(self.clock.now());
        let near = |at: usize| (1.0 - (along(at) - position).abs()).clamp(0.0, 1.0);
        let spaces = self.shelf.spaces().iter().enumerate();
        let chips: Vec<Chip<'_>> = spaces
            .map(|(at, space)| Chip {
                space,
                width: named(&space.name, look, window).mul_add(near(at), CHIP),
                near: near(at),
            })
            .collect();
        let whole: f32 = chips.iter().map(|chip| chip.width + GAP).sum();
        let room = self.width() - SWITCHER - END;
        let listed = chips.iter().enumerate();
        let passed: f32 = listed
            .map(|(at, chip)| (chip.width + GAP) * (position - along(at)).clamp(0.0, 1.0))
            .sum();
        let shift = passed.min((whole - GAP - room).max(0.0));
        let row = div().absolute().left(px(EDGE - shift)).flex().gap(px(GAP));
        div()
            .absolute()
            .left(px(SWITCHER - EDGE))
            .right(px(END))
            .top(px(grown(HEADER - CHIP, look) / 2.0))
            .h(px(grown(CHIP, look)))
            .overflow_x_hidden()
            .opacity((1.0 - self.stand.depth() * 2.0).max(0.0))
            .child(
                row.child(pill(&chips, look))
                    .children(chips.iter().map(|chip| self.chip(chip, look, cx))),
            )
            .into_any_element()
    }

    fn chip(
        &self,
        chip: &Chip<'_>,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let Chip { space, width, near } = *chip;
        let id = space.id.clone();
        let is_chosen = self.shelf.active().is_some_and(|one| one.id == space.id);
        let icon = div()
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .w(px(CHIP))
            .h(px(grown(CHIP, look)))
            .child(tile(&space.mark, px(GLYPH), look));
        let name = div()
            .min_w_0()
            .truncate()
            .font_family(look.heading)
            .text_size(Look::size(NAME))
            .line_height(px(grown(CHIP, look)))
            .opacity(near)
            .child(space.name.clone());
        let chip = div()
            .id(SharedString::from(space.id.as_str().to_owned()))
            .relative()
            .flex()
            .flex_none()
            .w(px(width))
            .h(px(grown(CHIP, look)))
            .on_click(cx.listener(move |view, _, _, cx| view.open_space(&id, cx)))
            .child(icon)
            .child(name);
        let sight = Sight::button(space.name.clone(), Thing::Space(space.id.clone()))
            .in_state(is_chosen.then_some(PartState::Selected));
        self.sights.note(chip, sight).into_any_element()
    }
}

fn pill(
    chips: &[Chip<'_>],
    look: &Look,
) -> Div {
    let width: f32 = chips.iter().map(|chip| chip.width * chip.near).sum();
    let before = |at: usize| -> f32 { chips.iter().take(at).map(|one| one.width + GAP).sum() };
    let placed = chips.iter().enumerate();
    let left: f32 = placed.map(|(at, chip)| before(at) * chip.near).sum();
    div()
        .absolute()
        .left(px(left))
        .w(px(width))
        .top(px(grown(PILL_TOP, look)))
        .h(px(grown(PILL, look)))
        .rounded(px(PILL_CORNER))
        .bg(look.raised())
        .shadow(shadow::sm(PILL_SHADE))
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
    (f32::from(line.width) + NAME_END).ceil().min(NAME_WIDEST)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use stage::Gesture;
    use ui::{Theme, ThemeMode};

    use super::*;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};
    use crate::view::draw::finder::FIELD;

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
}
