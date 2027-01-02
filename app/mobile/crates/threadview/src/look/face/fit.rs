use gpui::{AnyElement, IntoElement, ParentElement, Styled, div};

use crate::look::face::seating::Seating;

const SMALLEST: f32 = 0.75;
const FINGER: f32 = 44.0;
pub(super) const SHELL_GAP: f32 = 12.0;

#[derive(Clone, Copy)]
pub(super) struct Fit {
    pub(super) seating: Seating,
    pub(super) share: f32,
    pub(super) name: f32,
    pub(super) detail: f32,
    is_bare: bool,
}

impl Fit {
    pub(super) fn of(
        room: f32,
        (picture, others): (f32, f32),
        word: f32,
    ) -> Self {
        let free = room - picture;
        let beside = Self {
            seating: Seating::Beside,
            share: 1.0,
            name: free - others,
            detail: free - others,
            is_bare: picture + others <= 0.0,
        };
        if word <= beside.name {
            return beside;
        }
        let beside_the_picture = Self {
            seating: Seating::BesideThePicture,
            name: free,
            ..beside
        };
        if word <= free {
            return beside_the_picture;
        }
        Self {
            seating: Seating::Alone,
            share: (room / word).clamp(SMALLEST, 1.0),
            name: room,
            ..beside
        }
    }

    pub(super) fn below(
        &self,
        text: f32,
        scale: f32,
    ) -> f32 {
        if self.seating == Seating::Beside || self.is_bare {
            return text;
        }
        text.max(FINGER / scale)
    }
}

pub(super) fn stacked(
    name: AnyElement,
    below: impl IntoIterator<Item = AnyElement>,
    height: gpui::Pixels,
) -> AnyElement {
    let below = div()
        .flex()
        .items_center()
        .gap(gpui::px(SHELL_GAP))
        .h(height)
        .children(below);
    div()
        .flex_1()
        .min_w_0()
        .child(name)
        .child(below)
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_long_word_gets_the_room_then_gets_smaller_and_only_then_breaks() {
        let cases = [
            (360.0, Seating::Beside, 1.0),
            (330.0, Seating::BesideThePicture, 1.0),
            (250.0, Seating::Alone, 1.0),
            (200.0, Seating::Alone, 0.8),
            (100.0, Seating::Alone, SMALLEST),
        ];
        for (room, seating, share) in cases {
            let fit = Fit::of(room, (48.0, 60.0), 250.0);
            assert_eq!((fit.seating, fit.share), (seating, share), "{room}");
        }
    }

    #[test]
    fn what_stands_below_a_name_can_be_pressed() {
        let cases = [
            ((400.0, 60.0), 18.0, 18.0),
            ((260.0, 60.0), 0.0, 22.0),
            ((200.0, 0.0), 0.0, 0.0),
        ];
        for ((room, others), text, wanted) in cases {
            let fit = Fit::of(room, (0.0, others), 250.0);
            assert_eq!(fit.below(text, 2.0), wanted, "{room}");
        }
    }
}
