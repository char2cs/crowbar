mod dot_kind;
mod dot_set;
mod point;

pub use dot_kind::DotKind;
pub use dot_set::DotSet;
pub(crate) use point::FIELD_SIZE;
pub use point::Point;

use serde::{Deserialize, Serialize};

use crate::color::rgb::Rgb;

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct ColorDot {
    at: Point,
    color: Rgb,
}

impl ColorDot {
    pub(crate) fn new(
        at: Point,
        color: Rgb,
    ) -> Self {
        Self { at, color }
    }

    pub(crate) fn primary(dots: &[Self]) -> Option<Point> {
        dots.first().map(|dot| dot.at)
    }

    pub fn at(self) -> Point {
        self.at
    }

    pub fn color(self) -> Rgb {
        self.color
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_where_it_is_and_what_it_shows() {
        let (at, color) = (Point::new(300.0, 171.0), Rgb::from([253, 99, 101]));
        let dot = ColorDot::new(at, color);
        assert_eq!((dot.at(), dot.color()), (at, color), "the dot");
    }
}
