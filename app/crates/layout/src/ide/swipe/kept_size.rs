use crate::tree::geometry::rect::Rect;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct KeptSize {
    width: f32,
    height: f32,
}

impl KeptSize {
    pub(crate) const NONE: Self = Self {
        width: 0.0,
        height: 0.0,
    };

    pub(crate) fn of(rect: Rect) -> Self {
        Self {
            width: rect.width,
            height: rect.height,
        }
    }

    pub(crate) fn larger(
        self,
        other: Self,
    ) -> Self {
        Self {
            width: self.width.max(other.width),
            height: self.height.max(other.height),
        }
    }

    pub(crate) fn cornered_in(
        self,
        rect: Rect,
    ) -> Rect {
        Rect {
            width: self.width,
            height: self.height,
            ..rect
        }
    }

    pub(crate) fn centred_on(
        self,
        room: Rect,
    ) -> Rect {
        Rect {
            x: room.x + (room.width - self.width) / 2.0,
            ..self.cornered_in(room)
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_kept_size_sits_from_a_corner_or_centred_across_a_room() {
        let room = Rect {
            x: 100.0,
            y: 20.0,
            width: 200.0,
            height: 50.0,
        };
        let wide = Rect {
            width: 600.0,
            ..room
        };
        let kept = KeptSize::NONE.larger(KeptSize::of(wide));
        assert_eq!(kept.cornered_in(room), wide);
        assert_eq!(kept.centred_on(room), Rect { x: -100.0, ..wide });
    }
}
