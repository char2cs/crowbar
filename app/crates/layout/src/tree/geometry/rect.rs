use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct Rect {
    pub x: f32,
    pub y: f32,
    pub width: f32,
    pub height: f32,
}

impl Rect {
    pub(crate) fn is_valid(self) -> bool {
        [self.x, self.y, self.width, self.height]
            .iter()
            .all(|v| v.is_finite())
            && self.width >= 0.0
            && self.height >= 0.0
    }

    #[must_use]
    pub fn mix(
        self,
        to: Self,
        k: f32,
    ) -> Self {
        let at = |from: f32, to: f32| from + (to - from) * k;
        Self {
            x: at(self.x, to.x),
            y: at(self.y, to.y),
            width: at(self.width, to.width),
            height: at(self.height, to.height),
        }
    }

    #[must_use]
    pub fn overlap(
        self,
        bounds: Self,
    ) -> Self {
        let (x, y) = (self.x.max(bounds.x), self.y.max(bounds.y));
        let right = (self.x + self.width).min(bounds.x + bounds.width);
        let bottom = (self.y + self.height).min(bounds.y + bounds.height);
        Self {
            x,
            y,
            width: (right - x).max(0.0),
            height: (bottom - y).max(0.0),
        }
    }

    #[must_use]
    pub fn hull(
        self,
        other: Self,
    ) -> Self {
        let (x, y) = (self.x.min(other.x), self.y.min(other.y));
        let right = (self.x + self.width).max(other.x + other.width);
        let bottom = (self.y + self.height).max(other.y + other.height);
        Self {
            x,
            y,
            width: right - x,
            height: bottom - y,
        }
    }

    #[must_use]
    pub fn uncovered_by(
        self,
        cover: Self,
    ) -> Self {
        let hit = self.overlap(cover);
        if hit.width <= 0.0 || hit.height <= 0.0 {
            return self;
        }
        let (right, bottom) = (hit.x + hit.width, hit.y + hit.height);
        let sides = [
            Self {
                width: hit.x - self.x,
                ..self
            },
            Self {
                x: right,
                width: self.x + self.width - right,
                ..self
            },
            Self {
                height: hit.y - self.y,
                ..self
            },
            Self {
                y: bottom,
                height: self.y + self.height - bottom,
                ..self
            },
        ];
        let area = |side: &Self| side.width * side.height;
        let largest = sides.into_iter().max_by(|a, b| area(a).total_cmp(&area(b)));
        largest.unwrap_or(self)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const fn rect(
        x: f32,
        y: f32,
        width: f32,
        height: f32,
    ) -> Rect {
        Rect {
            x,
            y,
            width,
            height,
        }
    }

    #[test]
    fn mixing_two_rects_keeps_an_equal_size_exactly_and_runs_past_both_ends() {
        let (from, to) = (rect(100.0, 0.0, 598.3, 4.0), rect(900.0, 8.0, 598.3, 8.0));
        for k in [-0.04, 0.0, 0.37, 1.0, 1.04] {
            assert_eq!(from.mix(to, k).width, 598.3, "{k}");
        }
        assert_eq!(from.mix(to, 0.5), rect(500.0, 4.0, 598.3, 6.0));
    }

    #[test]
    fn what_a_cover_leaves_is_the_largest_side_beside_it() {
        let whole = rect(0.0, 0.0, 100.0, 80.0);
        let cases = [
            (rect(200.0, 0.0, 10.0, 80.0), whole),
            (rect(60.0, 0.0, 90.0, 80.0), rect(0.0, 0.0, 60.0, 80.0)),
            (rect(-10.0, -10.0, 40.0, 200.0), rect(30.0, 0.0, 70.0, 80.0)),
            (rect(0.0, 50.0, 100.0, 80.0), rect(0.0, 0.0, 100.0, 50.0)),
            (rect(0.0, -10.0, 100.0, 40.0), rect(0.0, 30.0, 100.0, 50.0)),
        ];
        for (cover, left) in cases {
            assert_eq!(whole.uncovered_by(cover), left, "{cover:?}");
        }
        let gone = whole.uncovered_by(rect(-1.0, -1.0, 200.0, 200.0));
        assert_eq!(gone.width * gone.height, 0.0, "{gone:?}");
        assert_eq!(
            whole.hull(rect(90.0, 70.0, 20.0, 20.0)),
            rect(0.0, 0.0, 110.0, 90.0)
        );
    }

    #[test]
    fn only_finite_rectangles_with_a_non_negative_size_are_valid() {
        assert!(
            rect(-10.0, 5.0, 0.0, 0.0).is_valid(),
            "origin may be negative, size may be zero"
        );
        let invalid = [
            rect(f32::NAN, 0.0, 1.0, 1.0),
            rect(0.0, f32::INFINITY, 1.0, 1.0),
            rect(0.0, 0.0, f32::NAN, 1.0),
            rect(0.0, 0.0, 1.0, f32::NEG_INFINITY),
            rect(0.0, 0.0, -1.0, 1.0),
            rect(0.0, 0.0, 1.0, -1.0),
        ];
        for bad in invalid {
            assert!(!bad.is_valid(), "{bad:?}");
        }
    }
}
