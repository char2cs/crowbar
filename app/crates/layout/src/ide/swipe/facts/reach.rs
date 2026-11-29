#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Reach {
    Fixed,
    Scrolls { back: bool, ahead: bool },
}

const SLACK: f32 = 0.5;

impl Reach {
    #[must_use]
    pub fn of(
        scrolled: f32,
        range: f32,
    ) -> Self {
        if range <= SLACK {
            return Self::Fixed;
        }
        Self::Scrolls {
            back: scrolled > SLACK,
            ahead: scrolled < range - SLACK,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_scroller_reaches_whichever_way_it_has_not_run_out() {
        let scrolls = |back, ahead| Reach::Scrolls { back, ahead };
        let cases = [
            ((0.0, 0.0), Reach::Fixed),
            ((0.0, 0.5), Reach::Fixed),
            ((0.0, 90.0), scrolls(false, true)),
            ((40.0, 90.0), scrolls(true, true)),
            ((89.6, 90.0), scrolls(true, false)),
        ];
        for ((scrolled, range), reach) in cases {
            assert_eq!(Reach::of(scrolled, range), reach, "{scrolled} of {range}");
        }
    }
}
