const A_LITTLE: f32 = 0.001;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Ways {
    pub(crate) first: f32,
    pub(crate) second: f32,
    pub(crate) third: f32,
}

impl Ways {
    #[must_use]
    pub const fn alike(length: f32) -> Self {
        Self {
            first: length,
            second: length,
            third: length,
        }
    }

    pub(crate) fn points_at(
        &self,
        position: f32,
    ) -> f32 {
        let Self {
            first,
            second,
            third,
        } = *self;
        if position < 1.0 {
            return position * first;
        }
        if position < 2.0 {
            return (position - 1.0).mul_add(second, first);
        }
        (position - 2.0).mul_add(third, first + second)
    }

    pub(crate) fn position_at(
        &self,
        points: f32,
    ) -> f32 {
        let Self {
            first,
            second,
            third,
        } = *self;
        if points < first {
            return points / first;
        }
        if points < first + second {
            return (points - first) / second + 1.0;
        }
        (points - first - second) / third + 2.0
    }

    pub(crate) fn length_ahead(
        &self,
        position: f32,
        speed: f32,
    ) -> f32 {
        let Self {
            first,
            second,
            third,
        } = *self;
        let ahead = speed.signum().mul_add(A_LITTLE, position);
        if ahead < 1.0 {
            return first;
        }
        if ahead < 2.0 {
            return second;
        }
        third
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const WAYS: Ways = Ways {
        first: 400.0,
        second: 500.0,
        third: 350.0,
    };

    #[test]
    fn every_page_has_a_way_of_its_own_length() {
        const CASES: [(f32, f32, f32); 7] = [
            (-0.5, -200.0, 400.0),
            (0.0, 0.0, 400.0),
            (0.5, 200.0, 400.0),
            (1.0, 400.0, 500.0),
            (1.5, 650.0, 500.0),
            (2.0, 900.0, 350.0),
            (4.0, 1600.0, 350.0),
        ];
        for (position, points, ahead) in CASES {
            assert_eq!(WAYS.points_at(position), points, "at {position}");
            assert_eq!(WAYS.position_at(points), position, "at {points}");
            assert_eq!(WAYS.length_ahead(position, 1.0), ahead, "at {position}");
        }
        let behind = [1.0, 2.0].map(|position| WAYS.length_ahead(position, -1.0));
        assert_eq!(behind, [400.0, 500.0]);
    }
}
