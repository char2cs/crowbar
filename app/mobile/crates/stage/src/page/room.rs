use crate::page::sides::Sides;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Room {
    pub width: f32,
    pub sides: Sides,
}

impl Room {
    pub(crate) fn inside(self) -> f32 {
        self.width - self.sides.left - self.sides.right
    }
}

impl From<f32> for Room {
    fn from(width: f32) -> Self {
        let sides = Sides::default();
        Self { width, sides }
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::{DUO, SIDEWAYS};

    #[test]
    fn what_can_be_read_is_as_wide_as_the_screen_between_its_sides() {
        for (room, inside) in [(DUO, 382.0), (SIDEWAYS, 756.0), (402.0.into(), 402.0)] {
            assert_eq!(room.inside(), inside, "{room:?}");
        }
    }
}
