use sheet::Frame;

use crate::journey::step::Step;
use crate::layout::Layout;
use crate::layout::block::Block;
use crate::layout::lens_place::LensPlace;
use crate::layout::shape::Shape;
use crate::layout::span::Span;

const STOPS: usize = 4;

type LensRules = [(Block, Span, f32); STOPS];

const PHONE: LensRules = [
    (
        Block {
            left: Span(0.0, 28.0),
            top: Span(1.0, -104.0),
            width: Span(1.0, -56.0),
        },
        Span(0.0, 54.0),
        27.0,
    ),
    (
        Block {
            left: Span(0.0, 16.0),
            top: Span(0.0, 116.0),
            width: Span(1.0, -32.0),
        },
        Span(1.0, -470.0),
        44.0,
    ),
    (
        Block {
            left: Span(1.0, -58.0),
            top: Span(0.0, 60.0),
            width: Span(0.0, 44.0),
        },
        Span(0.0, 44.0),
        22.0,
    ),
    (
        Block {
            left: Span(0.0, 28.0),
            top: Span(0.25, -100.5),
            width: Span(0.0, 54.0),
        },
        Span(0.0, 54.0),
        17.0,
    ),
];

const WIDE: LensRules = [
    (
        Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, 214.0),
            width: Span(0.0, 300.0),
        },
        Span(0.0, 56.0),
        28.0,
    ),
    (
        Block {
            left: Span(0.5, -20.0),
            top: Span(0.0, 84.0),
            width: Span(0.5, -64.0),
        },
        Span(1.0, -168.0),
        56.0,
    ),
    (
        Block {
            left: Span(1.0, -84.0),
            top: Span(0.0, 40.0),
            width: Span(0.0, 48.0),
        },
        Span(0.0, 48.0),
        24.0,
    ),
    (
        Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, -236.0),
            width: Span(0.0, 64.0),
        },
        Span(0.0, 64.0),
        20.0,
    ),
];

const UPRIGHT: LensRules = [
    (
        Block {
            left: Span(0.0, 72.0),
            top: Span(0.5, 234.0),
            width: Span(0.0, 320.0),
        },
        Span(0.0, 56.0),
        28.0,
    ),
    (
        Block {
            left: Span(0.0, 48.0),
            top: Span(0.0, 92.0),
            width: Span(1.0, -96.0),
        },
        Span(0.56, 0.0),
        56.0,
    ),
    (
        Block {
            left: Span(1.0, -84.0),
            top: Span(0.0, 40.0),
            width: Span(0.0, 48.0),
        },
        Span(0.0, 48.0),
        24.0,
    ),
    (
        Block {
            left: Span(0.0, 72.0),
            top: Span(0.5, -236.0),
            width: Span(0.0, 64.0),
        },
        Span(0.0, 64.0),
        20.0,
    ),
];

impl Layout {
    pub(crate) fn lens(
        &self,
        step: Step,
    ) -> LensPlace {
        let [welcome, scan, corner, spaces] = match self.shape {
            Shape::Phone => &PHONE,
            Shape::Wide => &WIDE,
            Shape::Upright => &UPRIGHT,
        };
        let (block, height, corner) = match step {
            Step::Welcome => welcome,
            Step::Scan => scan,
            Step::Address | Step::Print | Step::Code => corner,
            Step::Spaces => spaces,
        };
        let (top, height) = (block.top.of(self.height), height.of(self.height));
        let (top, height) = match step {
            Step::Welcome => (top - self.start_grows, height + self.start_grows),
            Step::Scan => (top, height - self.camera_gives(height)),
            _ => (top, height),
        };
        let frame = Frame {
            x: self.left + block.left.of(self.width),
            y: top,
            width: block.width.of(self.width),
            height,
        };
        LensPlace {
            frame,
            corner: *corner,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, px, size};

    use super::*;

    type Case = ((f32, f32), Step, [f32; 5]);

    const CASES: [Case; 9] = [
        (
            (402.0, 874.0),
            Step::Welcome,
            [28.0, 770.0, 346.0, 54.0, 27.0],
        ),
        (
            (402.0, 874.0),
            Step::Scan,
            [16.0, 116.0, 370.0, 404.0, 44.0],
        ),
        ((402.0, 874.0), Step::Code, [344.0, 60.0, 44.0, 44.0, 22.0]),
        (
            (402.0, 874.0),
            Step::Spaces,
            [28.0, 118.0, 54.0, 54.0, 17.0],
        ),
        (
            (1210.0, 834.0),
            Step::Welcome,
            [96.0, 631.0, 300.0, 56.0, 28.0],
        ),
        (
            (1210.0, 834.0),
            Step::Scan,
            [585.0, 84.0, 541.0, 666.0, 56.0],
        ),
        (
            (1210.0, 834.0),
            Step::Print,
            [1126.0, 40.0, 48.0, 48.0, 24.0],
        ),
        (
            (834.0, 1210.0),
            Step::Scan,
            [48.0, 92.0, 738.0, 677.6, 56.0],
        ),
        (
            (834.0, 1210.0),
            Step::Spaces,
            [72.0, 369.0, 64.0, 64.0, 20.0],
        ),
    ];

    fn numbers(place: LensPlace) -> [f32; 5] {
        let frame = place.frame;
        [frame.x, frame.y, frame.width, frame.height, place.corner]
    }

    #[test]
    fn the_button_the_camera_and_the_computer_have_their_places_on_each_device() {
        for ((width, height), step, wanted) in CASES {
            let layout = Layout::of((size(px(width), px(height)), Edges::default()), 0.0);
            let found = numbers(layout.lens(step));
            let mut pairs = found.iter().zip(wanted);
            let is_there = pairs.all(|(found, wanted)| (found - wanted).abs() < 0.01);
            assert!(is_there, "{step:?} at {width}: {found:?}");
        }
    }

    #[test]
    fn what_lies_beside_the_screen_moves_the_camera() {
        for (width, height) in [(402.0, 874.0), (1210.0, 834.0), (834.0, 1210.0)] {
            let alone = Layout::of((size(px(width), px(height)), Edges::default()), 0.0);
            let mut beside = alone;
            beside.left = 59.0;
            let [found, want] = [beside, alone].map(|layout| layout.lens(Step::Scan).frame);
            assert_eq!(
                (found.x, found.width),
                (want.x + 59.0, want.width),
                "{width}"
            );
        }
    }
}
