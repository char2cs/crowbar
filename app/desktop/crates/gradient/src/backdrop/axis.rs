const CUSTOM_ANGLE: f64 = -30.0;
const QUARTER_TURN: f64 = 90.0;

#[derive(Debug, Clone, Copy)]
pub(crate) struct Axis {
    angle: f64,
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
        Self {
            angle: QUARTER_TURN + slope.to_degrees(),
            start: left * cos + top * sin,
            span: across * cos + down * sin,
        }
    }

    pub(crate) fn tilted(size: [f64; 2]) -> Self {
        Self {
            angle: CUSTOM_ANGLE,
            start: 0.0,
            span: line_length(CUSTOM_ANGLE, size),
        }
    }

    pub(crate) fn fraction(
        self,
        at: [f64; 2],
        size: [f64; 2],
    ) -> f64 {
        let ([x, y], [width, height]) = (at, size);
        let (sin, cos) = self.angle.to_radians().sin_cos();
        let from_centre = (x - width / 2.0) * sin - (y - height / 2.0) * cos;
        let along = from_centre + line_length(self.angle, size) / 2.0;
        (along - self.start) / self.span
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
            let found = [axis.angle, axis.start, axis.span];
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
        assert!(
            (axis.fraction([1000.0, 1000.0], [1000.0, 1000.0])).abs() < 1e-9,
            "{axis:?}"
        );
        assert!(
            (axis.fraction([0.0, 0.0], [1000.0, 1000.0]) - 1.0).abs() < 1e-9,
            "{axis:?}"
        );
    }
}
