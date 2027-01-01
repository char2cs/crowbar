use std::time::{Duration, Instant};

use gpui::ScrollHandle;
use ui::Theme;

use crate::journey::pose::Pose;
use crate::journey::step::Step;
use crate::layout::Layout;
use crate::view::paint::part::fitting::Fitting;

const PHONE_LETTERS: (f32, f32) = (38.0, 42.0);
const COLUMN_LETTERS: (f32, f32) = (44.0, 52.0);
const PAD_LETTERS: (f32, f32) = (48.0, 52.0);

pub(crate) struct Easel {
    pub(crate) pose: Pose,
    pub(crate) layout: Layout,
    pub(crate) entrance: Option<Duration>,
    pub(crate) theme: Theme,
    pub(crate) now: Instant,
    pub(crate) fitting: Fitting,
    pub(crate) typed: ScrollHandle,
}

impl Easel {
    pub(crate) fn letters(
        layout: Layout,
        step: Step,
    ) -> (f32, f32) {
        if layout.is_phone() {
            return PHONE_LETTERS;
        }
        match step {
            Step::Address | Step::Print | Step::Code => COLUMN_LETTERS,
            Step::Welcome | Step::Scan | Step::Spaces => PAD_LETTERS,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, px, size};

    use super::*;

    #[test]
    fn titles_are_larger_where_there_is_room() {
        const CASES: [(f32, Step, f32); 4] = [
            (402.0, Step::Scan, 38.0),
            (402.0, Step::Code, 38.0),
            (1210.0, Step::Code, 44.0),
            (1210.0, Step::Scan, 48.0),
        ];
        for (width, step, wanted) in CASES {
            let screen = size(px(width), px(834.0));
            let layout = Layout::of((screen, Edges::default()), 0.0);
            let (letters, _) = Easel::letters(layout, step);
            assert!((letters - wanted).abs() < f32::EPSILON, "{step:?} {width}");
        }
    }
}
