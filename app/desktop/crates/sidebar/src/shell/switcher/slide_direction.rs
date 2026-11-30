const AGAINST_ORDER: f32 = -1.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SlideDirection {
    Forward,
    Backward,
}

impl SlideDirection {
    pub fn between(
        from: usize,
        to: usize,
        len: usize,
    ) -> Self {
        let wraps = 2 * from.abs_diff(to) > len;
        if (to >= from) == wraps {
            return Self::Backward;
        }
        Self::Forward
    }

    pub fn sign(self) -> f32 {
        match self {
            Self::Forward => 1.0,
            Self::Backward => AGAINST_ORDER,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (usize, usize, usize, SlideDirection);

    const CASES: &[Case] = &[
        (0, 1, 3, SlideDirection::Forward),
        (0, 2, 3, SlideDirection::Backward),
        (2, 0, 3, SlideDirection::Forward),
        (1, 0, 2, SlideDirection::Backward),
        (0, 2, 4, SlideDirection::Forward),
    ];

    #[test]
    fn the_slide_goes_the_short_way_round_the_space_order() {
        for &(from, to, len, wanted) in CASES {
            let found = SlideDirection::between(from, to, len);
            assert_eq!(found, wanted, "{from} to {to} of {len}");
        }
        assert_eq!(SlideDirection::Backward.sign(), -1.0);
    }
}
