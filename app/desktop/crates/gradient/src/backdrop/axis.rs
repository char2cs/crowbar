const CUSTOM_ANGLE: f64 = -30.0;
const QUARTER_TURN: f64 = 90.0;

#[derive(Debug, Clone, Copy)]
pub(crate) struct Axis {
    sin: f64,
    cos: f64,
    centre: [f64; 2],
    half_line: f64,
    start: f64,
    span: f64,
}

impl Axis {
    pub(crate) fn diagonal(size: [f64; 2]) -> Self {
        let [width, height] = size;
        let tan = height.atan2(width).tan();
        let across = width.min(width / tan);
        let down = height.min(height * tan);
        let slope = down.atan2(across);
        let (sin, cos) = slope.sin_cos();
        let (left, top) = ((width - across) / 2.0, (height - down) / 2.0);
        let angle = QUARTER_TURN + slope.to_degrees();
        let start = left * cos + top * sin;
        Self::along(angle, size, start, across * cos + down * sin)
    }

    pub(crate) fn tilted(size: [f64; 2]) -> Self {
        Self::along(CUSTOM_ANGLE, size, 0.0, line_length(CUSTOM_ANGLE, size))
    }

    fn along(
        angle: f64,
        size: [f64; 2],
        start: f64,
        span: f64,
    ) -> Self {
        let (sin, cos) = angle.to_radians().sin_cos();
        Self {
            sin,
            cos,
            centre: size.map(|side| side / 2.0),
            half_line: line_length(angle, size) / 2.0,
            start,
            span,
        }
    }

    pub(crate) fn fraction(
        self,
        [x, y]: [f64; 2],
    ) -> f64 {
        let [across, down] = self.centre;
        let from_centre = (x - across) * self.sin - (y - down) * self.cos;
        (from_centre + self.half_line - self.start) / self.span
    }
}

fn line_length(
    angle: f64,
    [width, height]: [f64; 2],
) -> f64 {
    let (sin, cos) = angle.to_radians().sin_cos();
    (width * sin).abs() + (height * cos).abs()
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = ([f64; 2], [f64; 3]);

    const CASES: &[Case] = &[
        ([1400.0, 900.0], [112.4536, 61.3825, 1514.8415]),
        ([1000.0, 1000.0], [135.0, 0.0, 1414.2136]),
        ([800.0, 1200.0], [156.0375, 54.1518, 1313.181]),
    ];

    #[test]
    fn the_base_gradient_follows_the_window_diagonal() {
        for &(size, expected) in CASES {
            let axis = Axis::diagonal(size);
            let angle = axis.sin.atan2(axis.cos).to_degrees();
            let found = [angle, axis.start, axis.span];
            let off = found
                .iter()
                .zip(expected)
                .any(|(a, b)| (a - b).abs() > 0.001);
            assert!(!off, "{size:?}: {found:?}");
        }
    }

    #[test]
    fn the_custom_gradient_spans_the_whole_gradient_line() {
        let axis = Axis::tilted([1000.0, 1000.0]);
        assert!((axis.fraction([1000.0, 1000.0])).abs() < 1e-9, "{axis:?}");
        assert!((axis.fraction([0.0, 0.0]) - 1.0).abs() < 1e-9, "{axis:?}");
    }
}
