use gpui::{Pixels, Point};
use sheet::{Answer, Phase};
use stage::Gesture;

use crate::phone::swift::heard::touches::point;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Stroke {
    pub(crate) gesture: Gesture,
    pub(crate) phase: Phase,
    pub(crate) moved: Point<Pixels>,
}

impl Stroke {
    pub(crate) fn told(
        gesture: Gesture,
        answer: &Answer,
    ) -> Option<Self> {
        let Answer::Slide {
            travelled,
            speed,
            phase,
            ..
        } = answer
        else {
            return None;
        };
        let moved = match phase {
            Phase::Began | Phase::Moved => point(*travelled),
            Phase::Ended => point(*speed),
            Phase::Cancelled => Point::default(),
        };
        Some(Self {
            gesture,
            phase: *phase,
            moved,
        })
    }

    pub(crate) fn is_over(self) -> bool {
        matches!(self.phase, Phase::Ended | Phase::Cancelled)
    }
}

#[cfg(test)]
mod tests {
    use gpui::px;

    use super::*;

    fn slide(phase: Phase) -> Answer {
        let at = |x: f32| sheet::Point { x, y: x };
        Answer::Slide {
            at: at(0.0),
            travelled: at(3.0),
            speed: at(7.0),
            phase,
        }
    }

    #[test]
    fn a_finger_that_lets_go_gives_its_speed() {
        for (phase, moved, is_over) in [
            (Phase::Began, 3.0, false),
            (Phase::Moved, 3.0, false),
            (Phase::Ended, 7.0, true),
            (Phase::Cancelled, 0.0, true),
        ] {
            let stroke = Stroke::told(Gesture::Strip, &slide(phase)).expect("a stroke");
            let want = gpui::point(px(moved), px(moved));
            assert_eq!(
                (stroke.moved, stroke.is_over()),
                (want, is_over),
                "{phase:?}"
            );
        }
    }

    #[test]
    fn another_answer_is_no_stroke() {
        assert_eq!(Stroke::told(Gesture::Strip, &Answer::NewThread), None);
    }
}
