const AT_THE_END: f32 = 1.0;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Reach {
    pub before: f32,
    pub after: f32,
}

impl Reach {
    pub(crate) fn can_go_back(self) -> bool {
        self.before > AT_THE_END
    }

    pub(crate) fn can_go_on(self) -> bool {
        self.after > AT_THE_END
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn less_than_a_point_left_counts_as_the_end() {
        const CASES: [(f32, bool); 4] = [(0.0, false), (-20.0, false), (1.0, false), (1.5, true)];
        for (left, can_go) in CASES {
            let [before, after] = [left, 0.0];
            let back = Reach { before, after };
            let [before, after] = [0.0, left];
            let on = Reach { before, after };
            assert_eq!((back.can_go_back(), back.can_go_on()), (can_go, false));
            assert_eq!((on.can_go_on(), on.can_go_back()), (can_go, false));
        }
    }
}
