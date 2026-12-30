#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub(crate) struct Place {
    pub(crate) left: f32,
    pub(crate) right: f32,
    pub(crate) shade: f32,
}

impl Place {
    pub(crate) fn spanning(
        left: f32,
        width: f32,
    ) -> Self {
        Self {
            left,
            right: left + width,
            shade: 0.0,
        }
    }

    pub(crate) fn shaded(
        self,
        shade: f32,
    ) -> Self {
        Self { shade, ..self }
    }

    pub(crate) fn width(self) -> f32 {
        self.right - self.left
    }

    pub(crate) fn toward(
        self,
        other: Self,
        share: f32,
    ) -> Self {
        self.combined(other, |from, to| (to - from).mul_add(share, from))
    }

    pub(crate) fn plus(
        self,
        other: Self,
    ) -> Self {
        self.combined(other, |one, more| one + more)
    }

    pub(crate) fn minus(
        self,
        other: Self,
    ) -> Self {
        self.combined(other, |one, less| one - less)
    }

    pub(crate) fn times(
        self,
        factor: f32,
    ) -> Self {
        self.combined(self, |one, _| one * factor)
    }

    fn combined(
        self,
        other: Self,
        join: impl Fn(f32, f32) -> f32,
    ) -> Self {
        Self {
            left: join(self.left, other.left),
            right: join(self.right, other.right),
            shade: join(self.shade, other.shade),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const HERE: Place = Place {
        left: 0.0,
        right: 400.0,
        shade: 0.0,
    };
    const THERE: Place = Place {
        left: -100.0,
        right: 200.0,
        shade: 0.2,
    };

    #[test]
    fn a_place_moves_to_another_edge_by_edge() {
        let cases = [
            (0.0, HERE),
            (0.5, Place::spanning(-50.0, 350.0).shaded(0.1)),
            (1.0, THERE),
        ];
        for (share, expected) in cases {
            assert_eq!(HERE.toward(THERE, share), expected, "at {share}");
        }
    }

    #[test]
    fn a_difference_brings_a_place_back() {
        let apart = THERE.minus(HERE);
        assert_eq!(HERE.plus(apart), THERE);
        assert_eq!(apart.times(2.0).left, -200.0);
        assert_eq!(apart.width(), -100.0);
    }
}
