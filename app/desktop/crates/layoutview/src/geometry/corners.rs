use std::f32::consts::FRAC_1_SQRT_2;

use layout::Rect;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Corners {
    pub top_left: f32,
    pub top_right: f32,
    pub bottom_left: f32,
    pub bottom_right: f32,
}

impl Corners {
    // PLATFORM: GPUI masks are square, so drawn content stands in from a rounded corner.
    #[must_use]
    pub(crate) fn clear_part(
        &self,
        part: Rect,
    ) -> Rect {
        let clear = |a: f32, b: f32| {
            let radius = a.max(b);
            let past_ring = radius * (1.0 - FRAC_1_SQRT_2) + f32::from(ui::stroke::HAIRLINE);
            past_ring.ceil() * f32::from(u8::from(radius > 0.0))
        };
        let left = clear(self.top_left, self.bottom_left);
        let right = clear(self.top_right, self.bottom_right);
        let top = clear(self.top_left, self.top_right);
        let bottom = clear(self.bottom_left, self.bottom_right);
        Rect {
            x: part.x + left,
            y: part.y + top,
            width: (part.width - left - right).max(0.0),
            height: (part.height - top - bottom).max(0.0),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const PART: Rect = Rect {
        x: 10.0,
        y: 20.0,
        width: 100.0,
        height: 80.0,
    };

    #[test]
    fn a_part_stands_in_only_from_the_sides_that_meet_a_rounded_corner() {
        let foot = Corners {
            bottom_left: 16.0,
            bottom_right: 16.0,
            ..Corners::default()
        };
        let cases = [
            (Corners::default(), (10.0, 20.0, 100.0, 80.0)),
            (foot, (16.0, 20.0, 88.0, 74.0)),
        ];
        for (corners, expected) in cases {
            let at = corners.clear_part(PART);
            assert_eq!((at.x, at.y, at.width, at.height), expected, "{corners:?}");
        }
    }
}
