pub(crate) mod block;
pub(crate) mod blocks;
pub(crate) mod foot;
pub(crate) mod lens_place;
mod lenses;
pub(crate) mod shape;
pub(crate) mod span;

use gpui::{Edges, Pixels, Size};

use crate::journey::step::Step;
use crate::layout::block::{Block, Place};
use crate::layout::blocks::{BLOCKS, Blocks};
use crate::layout::foot::Foot;
use crate::layout::shape::Shape;

const PAD_LEAST: f32 = 680.0;
const WIDEST_FIELD: f32 = 346.0;
const BOTTOM: f32 = 50.0;
const ABOVE_KEYBOARD: f32 = 12.0;
const FOOT_HEIGHT: f32 = 54.0;
const SMALLEST_CAMERA: f32 = 208.0;
const UNDER_CLOCK: f32 = 60.0;
const UNDER_BUTTONS: f32 = 108.0;
const UNDER_LENS: f32 = 8.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Layout {
    pub(crate) shape: Shape,
    pub(crate) left: f32,
    pub(crate) width: f32,
    pub(crate) height: f32,
    pub(crate) keyboard: f32,
    pub(crate) scale: f32,
    pub(crate) start_grows: f32,
}

impl Layout {
    pub(crate) fn of(
        (size, safe): (Size<Pixels>, Edges<Pixels>),
        keyboard: f32,
    ) -> Self {
        let width = f32::from(size.width - safe.left - safe.right);
        let height = f32::from(size.height);
        Self {
            shape: shape_of(width, height),
            left: safe.left.into(),
            width,
            height,
            keyboard,
            scale: 1.0,
            start_grows: 0.0,
        }
    }

    pub(crate) fn camera_gives(
        &self,
        height: f32,
    ) -> f32 {
        if self.shape == Shape::Wide || self.scale <= 1.0 {
            return 0.0;
        }
        (height - (height / self.scale).max(SMALLEST_CAMERA)).max(0.0)
    }

    pub(crate) fn under_camera(&self) -> Place {
        let (left, top, width) = self.at(|blocks| blocks.under_camera);
        let usual = Self {
            scale: 1.0,
            ..*self
        };
        let camera = usual.lens(Step::Scan).frame.height;
        (left, top - self.camera_gives(camera), width)
    }

    pub(crate) fn room(
        &self,
        step: Step,
    ) -> (f32, f32) {
        let lens = self.lens(step).frame;
        match step {
            Step::Welcome => (UNDER_CLOCK, self.height - lens.y),
            Step::Address | Step::Print | Step::Code => (UNDER_BUTTONS, self.keyboard),
            Step::Scan if self.shape == Shape::Wide => (UNDER_BUTTONS, 0.0),
            Step::Scan | Step::Spaces => (lens.y + lens.height + UNDER_LENS, 0.0),
        }
    }

    pub(crate) fn is_phone(&self) -> bool {
        self.shape == Shape::Phone
    }

    fn blocks(&self) -> &'static Blocks {
        let [phone, wide, upright] = &BLOCKS;
        match self.shape {
            Shape::Phone => phone,
            Shape::Wide => wide,
            Shape::Upright => upright,
        }
    }

    pub(crate) fn at(
        &self,
        block: fn(&Blocks) -> Block,
    ) -> Place {
        let block = block(self.blocks());
        (
            self.left + block.left.of(self.width),
            block.top.of(self.height),
            block.width.of(self.width),
        )
    }

    pub(crate) fn typed_at(
        &self,
        block: fn(&Blocks) -> Block,
    ) -> Place {
        let (left, top, width) = self.at(block);
        (left, top - self.lifted(), width)
    }

    pub(crate) fn field(&self) -> Place {
        let (left, top, width) = self.typed_at(|blocks| blocks.field);
        (left, top, width.min(WIDEST_FIELD))
    }

    fn lifted(&self) -> f32 {
        let is_typing = self.keyboard > 0.0 && !self.is_phone();
        if !is_typing {
            return 0.0;
        }
        let (_, foot, _) = self.at(|blocks| blocks.typing_foot);
        let lowest = self.height - self.keyboard - ABOVE_KEYBOARD - FOOT_HEIGHT;
        (foot - lowest).max(0.0)
    }

    pub(crate) fn foot(
        &self,
        step: Step,
    ) -> Foot {
        if self.is_phone() {
            let above = self.keyboard + ABOVE_KEYBOARD;
            return Foot::FromBottom(self.at(|blocks| blocks.typing_foot), above.max(BOTTOM));
        }
        Foot::FromTop(match step {
            Step::Address | Step::Code => self.typed_at(|blocks| blocks.typing_foot),
            Step::Print => self.at(|blocks| blocks.print_foot),
            Step::Spaces => self.at(|blocks| blocks.spaces_foot),
            Step::Welcome | Step::Scan => self.at(|blocks| blocks.scan_foot),
        })
    }
}

fn shape_of(
    width: f32,
    height: f32,
) -> Shape {
    if width < PAD_LEAST {
        return Shape::Phone;
    }
    if width > height {
        return Shape::Wide;
    }
    Shape::Upright
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, px, size};

    use super::*;

    type Device = (f32, f32);

    const PHONE: Device = (402.0, 874.0);
    const SMALL: Device = (375.0, 667.0);
    const WIDE: Device = (1210.0, 834.0);
    const UPRIGHT: Device = (834.0, 1210.0);

    fn layout(
        (width, height): Device,
        keyboard: f32,
    ) -> Layout {
        Layout::of((size(px(width), px(height)), Edges::default()), keyboard)
    }

    #[test]
    fn a_window_under_680_points_is_a_phone() {
        const CASES: [(Device, Shape); 5] = [
            (PHONE, Shape::Phone),
            ((679.0, 500.0), Shape::Phone),
            ((680.0, 1000.0), Shape::Upright),
            (UPRIGHT, Shape::Upright),
            (WIDE, Shape::Wide),
        ];
        for (device, wanted) in CASES {
            assert_eq!(layout(device, 0.0).shape, wanted, "{device:?}");
        }
    }

    type Case = (Device, fn(&Blocks) -> Block, (f32, f32));

    const CASES: [Case; 14] = [
        (PHONE, |blocks| blocks.welcome, (28.0, 212.0)),
        (PHONE, |blocks| blocks.heading, (28.0, 122.0)),
        (PHONE, |blocks| blocks.address_note, (28.0, 256.0)),
        (PHONE, |blocks| blocks.code_note, (28.0, 262.0)),
        (PHONE, |blocks| blocks.fingerprint, (28.0, 248.0)),
        (PHONE, |blocks| blocks.under_camera, (28.0, 548.0)),
        (PHONE, |blocks| blocks.arrival, (28.0, 194.0)),
        (PHONE, |blocks| blocks.places, (28.0, 384.0)),
        (WIDE, |blocks| blocks.heading, (403.0, 195.0)),
        (WIDE, |blocks| blocks.under_camera, (96.0, 313.0)),
        (WIDE, |blocks| blocks.arrival, (96.0, 265.0)),
        (WIDE, |blocks| blocks.places, (96.0, 383.0)),
        (UPRIGHT, |blocks| blocks.welcome, (72.0, 331.0)),
        (UPRIGHT, |blocks| blocks.under_camera, (72.0, 817.6)),
    ];

    #[test]
    fn words_stand_where_they_were_drawn() {
        for (at, (device, block, (left, top))) in CASES.into_iter().enumerate() {
            let found = layout(device, 0.0).at(block);
            let is_there = (found.0 - left).abs() < 0.01 && (found.1 - top).abs() < 0.01;
            assert!(is_there, "case {at}: {found:?}");
        }
    }

    #[test]
    fn what_goes_on_is_never_under_the_keyboard() {
        const CASES: [(Device, f32); 5] = [
            (PHONE, 336.0),
            (SMALL, 260.0),
            (WIDE, 420.0),
            (UPRIGHT, 330.0),
            (WIDE, 0.0),
        ];
        for (device, keyboard) in CASES {
            let layout = layout(device, keyboard);
            let lowest = match layout.foot(Step::Address) {
                Foot::FromBottom(_, above) => layout.height - above,
                Foot::FromTop((_, top, _)) => top + FOOT_HEIGHT,
            };
            assert!(lowest < layout.height - keyboard, "{device:?} {keyboard}");
        }
    }

    #[test]
    fn what_lies_beside_the_screen_moves_the_words() {
        let safe = Edges {
            left: px(59.0),
            right: px(84.0),
            ..Edges::default()
        };
        for device in [PHONE, WIDE, UPRIGHT] {
            let whole = size(px(device.0 + 59.0 + 84.0), px(device.1));
            let (beside, alone) = (Layout::of((whole, safe), 0.0), layout(device, 0.0));
            let (found, want) = (
                beside.at(|blocks| blocks.heading),
                alone.at(|blocks| blocks.heading),
            );
            assert_eq!(found, (want.0 + 59.0, want.1, want.2), "{device:?}");
        }
    }
}
