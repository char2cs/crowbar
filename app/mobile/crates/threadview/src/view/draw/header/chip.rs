use std::ops::Range;

use gpui::{Div, IntoElement, ParentElement, Styled, div, px};
use sidebar::Project;
use ui::{FittedText, shadow};

use crate::look::Look;
use crate::look::along::along;
use crate::look::face::GLYPH;
use crate::look::tile::tile;
use crate::view::draw::grown;

pub(super) const CHIP: f32 = 44.0;
const GAP: f32 = 4.0;
pub(crate) const PILL: f32 = 40.0;
const PILL_TOP: f32 = 2.0;
const PILL_CORNER: f32 = 14.0;
const PILL_SHADE: f32 = 0.15;
pub(super) const SHADE_ROOM: f32 = 12.0;
pub(super) const NAME: f32 = 23.0;
const NAME_LINE: f32 = 26.0;
const NAME_START: f32 = 1.0;
const NAME_END: f32 = 15.0;
pub(super) const NAME_ROOM: f32 = NAME_START + NAME_END;
const HALF: f32 = 0.5;

pub(super) struct Chip {
    pub(super) space: Project,
    left: f32,
    width: f32,
    named: f32,
    near: f32,
}

pub(super) fn in_a_row(
    spaces: Vec<(Project, f32)>,
    (position, middle): (f32, f32),
) -> Vec<Chip> {
    let mut end = 0.0;
    let placed = spaces.into_iter().enumerate().map(|(at, (space, named))| {
        let near = (1.0 - (along(at) - position).abs()).clamp(0.0, 1.0);
        let chip = Chip::placed((space, named), near, end);
        end += chip.width + GAP;
        chip
    });
    let mut chips: Vec<Chip> = placed.collect();
    let shift = middle - weighted(&chips, |chip| chip.left + chip.width * HALF);
    for chip in &mut chips {
        chip.left += shift;
    }
    chips
}

fn weighted(
    chips: &[Chip],
    of: impl Fn(&Chip) -> f32,
) -> f32 {
    let near: f32 = chips.iter().map(|chip| chip.near).sum();
    let sum: f32 = chips.iter().map(|chip| of(chip) * chip.near).sum();
    sum / near.max(f32::EPSILON)
}

impl Chip {
    fn placed(
        (space, named): (Project, f32),
        near: f32,
        left: f32,
    ) -> Self {
        Self {
            space,
            left,
            width: named.mul_add(near, CHIP),
            named,
            near,
        }
    }

    pub(super) fn is_within(
        &self,
        along: &Range<f32>,
    ) -> bool {
        self.left < along.end && self.left + self.width > along.start
    }

    pub(super) fn drawn(
        &self,
        look: &Look,
    ) -> Div {
        let icon = div()
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .w(px(CHIP))
            .h(px(grown(CHIP, look)))
            .child(tile(&self.space.mark, px(GLYPH), look));
        let height = grown(CHIP, look);
        let name = self.space.name.clone();
        let name = FittedText::line(name, (NAME, NAME_LINE), (height, look.scale));
        let name = div()
            .w(px(self.named))
            .h(px(height))
            .flex()
            .items_center()
            .pl(px(NAME_START))
            .pr(px(NAME_END))
            .font_family(look.heading)
            .opacity(((self.near - HALF) / HALF).max(0.0))
            .child(name.flex_1());
        div()
            .absolute()
            .left(px(self.left))
            .top(px(SHADE_ROOM))
            .w(px(self.width))
            .h(px(grown(CHIP, look)))
            .flex()
            .child(icon)
            .child(div().flex_1().min_w_0().overflow_hidden().child(name))
    }
}

pub(super) fn pill(
    chips: &[Chip],
    look: &Look,
) -> Div {
    div()
        .absolute()
        .left(px(weighted(chips, |chip| chip.left)))
        .w(px(weighted(chips, |chip| chip.width)))
        .top(px(grown(PILL_TOP, look) + SHADE_ROOM))
        .h(px(grown(PILL, look)))
        .rounded(px(PILL_CORNER))
        .bg(look.raised())
        .shadow(shadow::sm(PILL_SHADE))
}

pub(super) fn picture(
    chips: &[Chip],
    along: &Range<f32>,
    look: &Look,
) -> impl IntoElement + use<> {
    let around = along.start - SHADE_ROOM..along.end + SHADE_ROOM;
    let named = |chip: &&Chip| chip.near > 0.0;
    let is_raised = chips
        .iter()
        .filter(named)
        .any(|chip| chip.is_within(&around));
    let seen = chips.iter().filter(|chip| chip.is_within(along));
    div()
        .relative()
        .size_full()
        .children(is_raised.then(|| pill(chips, look)))
        .children(seen.map(|chip| chip.drawn(look)))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::shell::project;

    #[test]
    fn the_middle_is_held_wherever_the_finger_is() {
        const MIDDLE: f32 = 135.0;
        let named = [60.0, 100.0, 40.0];
        for position in [-0.3, 0.0, 0.4, 1.0, 1.7, 2.3] {
            let spaces = named.map(|named| (project("here", "home"), named));
            let chips = in_a_row(spaces.to_vec(), (position, MIDDLE));
            let middle = weighted(&chips, |chip| chip.left + chip.width * HALF);
            assert!((middle - MIDDLE).abs() < 0.01, "{position}: {middle}");
            let gaps = chips.iter().zip(chips.iter().skip(1));
            let mut gaps = gaps.map(|(one, next)| next.left - one.left - one.width);
            assert!(gaps.all(|gap| (gap - GAP).abs() < 0.01), "{position}");
        }
    }
}
