use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct Frame {
    pub x: f32,
    pub y: f32,
    pub width: f32,
    pub height: f32,
}

impl Frame {
    #[must_use]
    pub fn square(
        (x, y): (f32, f32),
        side: f32,
    ) -> Self {
        Self {
            x,
            y,
            width: side,
            height: side,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_square_is_as_wide_as_it_is_high() {
        let frame = Frame::square((12.0, 68.0), 44.0);
        assert_eq!((frame.x, frame.y), (12.0, 68.0));
        assert_eq!((frame.width, frame.height), (44.0, 44.0));
    }
}
