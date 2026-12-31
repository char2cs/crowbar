use sheet::{Answer, Phase, Point};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Swipe {
    pub(crate) travelled: Point,
    pub(crate) speed: Point,
    pub(crate) phase: Phase,
}

impl Swipe {
    pub(crate) fn of(answer: &Answer) -> Option<Self> {
        let Answer::Slide {
            travelled,
            speed,
            phase,
            ..
        } = *answer
        else {
            return None;
        };
        Some(Self {
            travelled,
            speed,
            phase,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_slide_is_a_swipe() {
        let (travelled, speed) = (Point { x: 40.0, y: 2.0 }, Point { x: 1.5, y: 0.0 });
        let slide = Answer::Slide {
            at: Point { x: 0.0, y: 0.0 },
            travelled,
            speed,
            phase: Phase::Moved,
        };
        let swipe = Swipe {
            travelled,
            speed,
            phase: Phase::Moved,
        };
        assert_eq!(Swipe::of(&slide), Some(swipe));
        assert_eq!(Swipe::of(&Answer::Leave), None);
    }
}
