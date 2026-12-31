use std::f64::consts::PI;

pub(crate) const FIELD_SIZE: f64 = 342.0;
const CENTRE: f64 = FIELD_SIZE / 2.0;
const RADIUS: f64 = FIELD_SIZE / 2.0;
const FULL_TURN: f64 = 360.0;
const HALF_TURN: f64 = 180.0;

#[derive(Debug, Clone, Copy, PartialEq, serde::Serialize, serde::Deserialize)]
pub struct Point {
    x: f64,
    y: f64,
}

impl Point {
    pub const fn new(
        x: f64,
        y: f64,
    ) -> Self {
        Self { x, y }
    }

    pub fn at_share([x, y]: [f64; 2]) -> Self {
        Self::new(x * FIELD_SIZE, y * FIELD_SIZE)
    }

    pub fn share(self) -> [f64; 2] {
        [self.x, self.y].map(|place| place / FIELD_SIZE)
    }

    pub fn x(self) -> f64 {
        self.x
    }

    pub fn y(self) -> f64 {
        self.y
    }

    #[must_use]
    pub fn clamped(self) -> Self {
        if self.reach() <= RADIUS {
            return self;
        }
        Self::around((self.y - CENTRE).atan2(self.x - CENTRE), RADIUS)
    }

    pub(crate) fn orbiting(
        degrees: f64,
        distance: f64,
    ) -> Self {
        Self::around(degrees * PI / HALF_TURN, distance)
    }

    pub(crate) fn bearing(self) -> f64 {
        let degrees = (self.y - CENTRE).atan2(self.x - CENTRE).to_degrees();
        (degrees + FULL_TURN) % FULL_TURN
    }

    pub(crate) fn orbit(self) -> f64 {
        self.reach().min(RADIUS)
    }

    fn around(
        radians: f64,
        distance: f64,
    ) -> Self {
        let (across, down) = (radians.cos(), radians.sin());
        Self::new(CENTRE + distance * across, CENTRE + distance * down)
    }

    fn reach(self) -> f64 {
        let (dx, dy) = (self.x - CENTRE, self.y - CENTRE);
        (dx * dx + dy * dy).sqrt()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = ((f64, f64), (f64, f64));

    const CASES: &[Case] = &[
        ((171.0, 171.0), (171.0, 171.0)),
        ((300.0, 171.0), (300.0, 171.0)),
        ((600.0, 171.0), (342.0, 171.0)),
        ((171.0, -40.0), (171.0, 0.0)),
        ((0.0, 0.0), (50.0847, 50.0847)),
    ];

    #[test]
    fn clamping_keeps_a_point_inside_the_circle() {
        for &((x, y), (left, top)) in CASES {
            let clamped = Point::new(x, y).clamped();
            let near = (clamped.x() - left).abs() < 0.001 && (clamped.y() - top).abs() < 0.001;
            assert!(near, "({x}, {y}): {clamped:?}");
        }
    }

    #[test]
    fn a_share_of_the_field_is_a_point_and_back() {
        const CASES: &[([f64; 2], Point)] = &[
            ([0.0, 0.0], Point::new(0.0, 0.0)),
            ([0.5, 1.0], Point::new(171.0, 342.0)),
        ];
        for &(share, point) in CASES {
            assert_eq!(Point::at_share(share), point, "{share:?}");
            assert_eq!(point.share(), share, "{point:?}");
        }
    }
}
