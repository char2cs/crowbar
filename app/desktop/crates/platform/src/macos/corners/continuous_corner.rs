const REACH: f64 = 1.528_665;
const DIAGONAL_INSET: f64 = 1.0 - std::f64::consts::FRAC_1_SQRT_2;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct ContinuousCorner {
    pub(crate) extent: f64,
    exponent: f64,
}

const SQUARE: ContinuousCorner = ContinuousCorner {
    extent: 0.0,
    exponent: 2.0,
};

impl ContinuousCorner {
    pub(crate) fn new(
        radius: f64,
        room: f64,
    ) -> Self {
        if radius <= 0.0 {
            return SQUARE;
        }
        let extent = (radius * REACH).clamp(radius, room.max(radius));
        let exponent = -(1.0 - DIAGONAL_INSET * radius / extent).log2().recip();
        Self { extent, exponent }
    }

    pub(crate) fn point(
        self,
        turn: f64,
    ) -> (f64, f64) {
        let angle = turn * std::f64::consts::FRAC_PI_2;
        let reach = |part: f64| self.extent * (1.0 - part.max(0.0).powf(2.0 / self.exponent));
        (reach(angle.cos()), reach(angle.sin()))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_reaches_past_its_radius_only_as_far_as_there_is_room() {
        const CASES: [(f64, f64, f64); 4] = [
            (10.0, 100.0, 15.286_65),
            (10.0, 12.0, 12.0),
            (10.0, 8.0, 10.0),
            (0.0, 100.0, 0.0),
        ];
        for (radius, room, extent) in CASES {
            let corner = ContinuousCorner::new(radius, room);
            assert!((corner.extent - extent).abs() < 1e-9, "{radius} in {room}");
        }
        let circle = ContinuousCorner::new(10.0, 10.0);
        assert!(
            (circle.exponent - 2.0).abs() < 1e-9,
            "a capsule end is round"
        );
    }

    #[test]
    fn it_runs_from_one_edge_to_the_other_through_the_arc_s_diagonal() {
        let corner = ContinuousCorner::new(10.0, 100.0);
        let near = |(x, y): (f64, f64), (left, top): (f64, f64)| {
            (x - left).abs() < 1e-3 && (y - top).abs() < 1e-3
        };
        assert!(near(corner.point(0.0), (0.0, corner.extent)));
        assert!(near(corner.point(0.5), (2.929, 2.929)));
        assert!(near(corner.point(1.0), (corner.extent, 0.0)));
    }
}
