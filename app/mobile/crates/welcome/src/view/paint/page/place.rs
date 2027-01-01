use std::cmp::Ordering;

use gpui::{
    Div, FontWeight, InteractiveElement as _, ParentElement as _, SharedString, Stateful,
    Styled as _, div, font, px,
};
use ui::TrackedText;
use ui::{PartState, ReadPart};

use crate::parts::space::Space;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::look::Look;

pub(crate) const HEIGHT: f32 = 240.0;
const ON_PHONE: (f32, (f32, f32)) = (290.0, (78.0, 80.0));
const ON_PAD: (f32, (f32, f32)) = (500.0, (116.0, 112.0));
const TILE: f32 = 60.0;
const TILE_ROUND: f32 = 0.28;
const TILE_LETTER: f32 = 0.56;
const NAME_TRACKING: f32 = -0.015;
const NAME_GAPS: (f32, f32) = (18.0, 2.0);
const THREADS: (f32, f32) = (17.0, 24.0);

pub(crate) fn place(
    space: &Space,
    from_picked: Ordering,
    drawing: &Drawing<'_>,
) -> Stateful<Div> {
    let look = drawing.look;
    let (width, letters) = room(drawing);
    let letters = (&font(look.heading), letters);
    let words = [space.name.as_str()];
    let letters = drawing.easel.fitting.fitted(words, letters, width);
    let (size, line) = THREADS;
    let threads = div()
        .text_size(px(size * look.scale))
        .line_height(px(line * look.scale))
        .text_color(look.quiet)
        .child(space.threads.told());
    let id = format!("space {}", space.id);
    let place = div()
        .id(SharedString::from(id.clone()))
        .relative()
        .w(px(width))
        .text_color(look.ink)
        .child(tile(&space.name, look))
        .child(name(space, letters, look))
        .child(threads);
    let selected = from_picked.is_eq().then_some(PartState::Selected);
    let told = ReadPart::button(id, space.name.clone())
        .valued(Some(space.threads.told()))
        .in_state(selected);
    drawing.noted(place, told)
}

fn room(drawing: &Drawing<'_>) -> (f32, (f32, f32)) {
    if drawing.easel.layout.is_phone() {
        return ON_PHONE;
    }
    ON_PAD
}

fn name(
    space: &Space,
    (size, line): (f32, f32),
    look: &Look,
) -> Div {
    let (above, below) = NAME_GAPS;
    div()
        .mt(px(above))
        .mb(px(below))
        .font_family(look.heading)
        .text_size(px(size))
        .line_height(px(line))
        .truncate()
        .child(TrackedText::new(space.name.clone(), NAME_TRACKING))
}

fn tile(
    name: &str,
    look: &Look,
) -> Div {
    let letter = name.chars().next().map(char::to_uppercase);
    div()
        .flex()
        .items_center()
        .justify_center()
        .size(px(TILE))
        .rounded(px(TILE * TILE_ROUND))
        .bg(look.accent)
        .text_color(look.on_accent)
        .text_size(px(TILE * TILE_LETTER))
        .font_weight(FontWeight::BOLD)
        .children(letter.map(|letter| letter.to_string()))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::PartState;

    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn the_picked_space_says_so(cx: &mut TestAppContext) {
        const CASES: [(&str, &[PartState]); 2] =
            [("space Home", &[PartState::Selected]), ("space Work", &[])];
        let mut opened = Opened::connected(&["Home", "Work"], cx);
        for (id, wanted) in CASES {
            let told = opened.elements();
            let place = told.iter().find(|element| element.id == id);
            assert_eq!(place.map(|place| place.states.as_slice()), Some(wanted));
        }
    }
}
