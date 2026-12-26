use std::time::{Duration, Instant};

use layout::Rect;
use ui::{CubicBezier, Glide, Motion};

const LEAVE: Duration = Duration::from_millis(180);
const CURVE: CubicBezier = CubicBezier::new(0.2, 0.7, 0.3, 1.0);

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct IdeGhost {
    from: Rect,
    to: Rect,
    glide: Glide,
    at: Rect,
}

impl IdeGhost {
    pub(crate) fn leaving(
        (from, to): (Rect, Rect),
        (now, motion): (Instant, Motion),
    ) -> Option<Self> {
        let mut glide = Glide::resting(0.0, LEAVE, CURVE);
        glide.go_to(1.0, now, motion);
        (!motion.is_reduced()).then_some(Self {
            from,
            to,
            glide,
            at: from,
        })
    }

    pub(crate) fn step(
        &mut self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.at = self.from.mix(self.to, self.glide.value(now, motion));
        self.glide.is_running(now, motion)
    }

    pub(crate) fn at(&self) -> Rect {
        self.at
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_left_card_slides_out_in_180_ms() {
        let rect = |x| Rect {
            x,
            y: 8.0,
            width: 400.0,
            height: 500.0,
        };
        let (now, motion) = (Instant::now(), Motion::default());
        let ghost = IdeGhost::leaving((rect(300.0), rect(900.0)), (now, motion));
        let mut ghost = ghost.expect("moving");
        assert_eq!(ghost.at(), rect(300.0));
        assert!(ghost.step((now + LEAVE / 2, motion)));
        assert!(ghost.at().x > 600.0 && ghost.at().x < 900.0, "{ghost:?}");
        assert!(!ghost.step((now + LEAVE, motion)), "gone");
        let still = (now, Motion::reduced());
        assert_eq!(IdeGhost::leaving((rect(0.0), rect(9.0)), still), None);
    }
}
