use serde::{Deserialize, Serialize};

use crate::color::color_dot::Point;

const FULL_TURN: f64 = 360.0;
const COMPLEMENT: &[f64] = &[180.0];
const SINGLE_ANALOGOUS: &[f64] = &[310.0];
const SPLIT_COMPLEMENT: &[f64] = &[150.0, 210.0];
const ANALOGOUS: &[f64] = &[50.0, 310.0];
const TRIAD: &[f64] = &[120.0, 240.0];

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Harmony {
    Complementary,
    SingleAnalogous,
    SplitComplementary,
    Analogous,
    Triadic,
    #[default]
    Floating,
    Free,
}

impl Harmony {
    const ALL: [Self; 7] = [
        Self::Complementary,
        Self::SingleAnalogous,
        Self::SplitComplementary,
        Self::Analogous,
        Self::Triadic,
        Self::Floating,
        Self::Free,
    ];

    pub fn positions(
        self,
        primary: Point,
    ) -> Vec<Point> {
        let (bearing, distance) = (primary.bearing(), primary.orbit());
        let others = self
            .angles()
            .iter()
            .map(|offset| Point::orbiting((bearing + offset) % FULL_TURN, distance));
        std::iter::once(primary).chain(others).collect()
    }

    pub(crate) fn with_angles(count: usize) -> Self {
        let found = Self::ALL
            .into_iter()
            .find(|harmony| harmony.angles().len() == count);
        found.unwrap_or_default()
    }

    pub(crate) fn next_among(
        self,
        count: usize,
    ) -> Self {
        Self::ALL
            .into_iter()
            .filter(|harmony| harmony.angles().len() == count || *harmony == Self::Free)
            .skip_while(|harmony| *harmony != self)
            .nth(1)
            .unwrap_or_else(|| Self::with_angles(count))
    }

    fn angles(self) -> &'static [f64] {
        match self {
            Self::Complementary => COMPLEMENT,
            Self::SingleAnalogous => SINGLE_ANALOGOUS,
            Self::SplitComplementary => SPLIT_COMPLEMENT,
            Self::Analogous => ANALOGOUS,
            Self::Triadic => TRIAD,
            Self::Floating | Self::Free => &[],
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (Harmony, (f64, f64), &'static [(f64, f64)]);

    const CASES: &[Case] = &[
        (Harmony::Complementary, (300.0, 171.0), &[(42.0, 171.0)]),
        (
            Harmony::SingleAnalogous,
            (300.0, 171.0),
            &[(253.920, 72.180)],
        ),
        (
            Harmony::SplitComplementary,
            (300.0, 171.0),
            &[(59.283, 235.5), (59.283, 106.5)],
        ),
        (
            Harmony::Analogous,
            (300.0, 171.0),
            &[(253.920, 269.820), (253.920, 72.180)],
        ),
        (
            Harmony::Triadic,
            (300.0, 171.0),
            &[(106.5, 282.717), (106.5, 59.283)],
        ),
        (Harmony::Floating, (300.0, 171.0), &[]),
        (Harmony::Complementary, (350.0, 171.0), &[(0.0, 171.0)]),
    ];

    fn near(
        at: Point,
        (left, top): (f64, f64),
    ) -> bool {
        (at.x() - left).abs() < 0.01 && (at.y() - top).abs() < 0.01
    }

    #[test]
    fn the_primary_leads_and_the_others_follow_its_clamped_distance() {
        for &(harmony, (x, y), others) in CASES {
            let primary = Point::new(x, y);
            let positions = harmony.positions(primary);
            assert_eq!(
                positions.first(),
                Some(&primary),
                "{harmony:?} from ({x}, {y})"
            );
            assert_eq!(
                positions.len(),
                others.len() + 1,
                "{harmony:?} from ({x}, {y})"
            );
            let far = positions
                .iter()
                .skip(1)
                .zip(others)
                .find(|&(at, &other)| !near(*at, other));
            assert_eq!(far, None, "{harmony:?} from ({x}, {y})");
        }
    }
}
