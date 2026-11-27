use crate::backdrop::axis::Axis;
use crate::rgb::{CHANNELS, Rgba};

const CLEAR: Rgba = Rgba::new([0.0; CHANNELS], 0.0);

#[derive(Debug, Clone, PartialEq)]
pub enum Fill {
    Solid(Rgba),
    Custom(Vec<Rgba>),
    Blend {
        base: Vec<Rgba>,
        overlay: Vec<Vec<Rgba>>,
    },
}

impl Fill {
    pub fn sample(
        &self,
        at: [f64; 2],
        size: [f64; 2],
    ) -> Rgba {
        match self {
            Self::Solid(color) => *color,
            Self::Custom(stops) => ramp(stops, Axis::tilted(size).fraction(at, size)),
            Self::Blend { base, overlay } => {
                let under = ramp(base, Axis::diagonal(size).fraction(at, size));
                let ([x, y], [width, height]) = (at, size);
                let over = strip(overlay, x, width).map(|stops| ramp(stops, y / height));
                over.map_or(under, |color| color.over(under))
            },
        }
    }
}

fn strip(
    overlay: &[Vec<Rgba>],
    x: f64,
    width: f64,
) -> Option<&Vec<Rgba>> {
    let column = (width / count(overlay.len())).ceil();
    let mut strips = overlay.iter().zip(1_u32..);
    let found = strips.find(|&(_, next)| x < column * f64::from(next));
    found.map(|(stops, _)| stops).or_else(|| overlay.last())
}

fn ramp(
    stops: &[Rgba],
    fraction: f64,
) -> Rgba {
    let steps = count(stops.len().saturating_sub(1));
    let position = (fraction * steps).clamp(0.0, steps);
    let pairs = stops.iter().zip(stops.iter().skip(1)).zip(0_u32..);
    let mut shares = pairs.map(|(pair, step)| (pair, position - f64::from(step)));
    match shares.find(|&(_, share)| share <= 1.0) {
        Some(((from, to), share)) => from.toward(*to, share),
        None => stops.last().copied().unwrap_or(CLEAR),
    }
}

fn count(length: usize) -> f64 {
    f64::from(u32::try_from(length).unwrap_or(u32::MAX))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backdrop::{Backing, Conditions, Scheme};
    use crate::gradient::fill;
    use crate::test_support::{near, theme};

    type Corner = ([f64; 2], [f64; 3]);

    const RED: [u8; 3] = [255, 0, 0];
    const BLUE: [u8; 3] = [0, 0, 255];
    const GREEN: [u8; 3] = [0, 255, 0];
    const SQUARE: [f64; 2] = [1000.0, 1000.0];

    fn light(dots: &[[u8; 3]]) -> Fill {
        let conditions = Conditions::new(Scheme::Light, Backing::Translucent);
        fill(&theme(dots, &[], 0.5), conditions)
    }

    fn same(
        found: Rgba,
        expected: Rgba,
    ) -> bool {
        near(found, expected.channels(), expected.alpha())
    }

    #[test]
    fn the_base_stops_sit_along_the_diagonal() {
        let blend = light(&[RED, BLUE]);
        let Fill::Blend { base, .. } = &blend else {
            panic!("a blend: {blend:?}");
        };
        for (stop, step) in base.iter().zip(0_u32..) {
            let at = 1000.0 * f64::from(step) / 11.0;
            assert!(same(blend.sample([at, at], SQUARE), *stop), "stop {step}");
        }
    }

    #[test]
    fn a_custom_gradient_runs_from_the_bottom_right_to_the_top_left() {
        const CASES: &[Corner] = &[
            ([1000.0, 1000.0], [255.0, 0.0, 0.0]),
            ([0.0, 0.0], [0.0, 0.0, 255.0]),
            ([500.0, 500.0], [127.5, 0.0, 127.5]),
        ];
        let stops = vec![
            Rgba::new([255.0, 0.0, 0.0], 1.0),
            Rgba::new([0.0, 0.0, 255.0], 1.0),
        ];
        let custom = Fill::Custom(stops);
        for &(at, channels) in CASES {
            assert!(near(custom.sample(at, SQUARE), channels, 1.0), "{at:?}");
        }
    }

    #[test]
    fn a_fading_stop_mixes_by_its_alpha_and_the_ends_hold() {
        let fade = Fill::Custom(vec![
            Rgba::new([255.0, 0.0, 0.0], 1.0),
            Rgba::new([0.0, 0.0, 255.0], 0.0),
        ]);
        assert!(
            near(fade.sample([500.0, 500.0], SQUARE), [255.0, 0.0, 0.0], 0.5),
            "middle"
        );
        assert!(
            near(
                fade.sample([2000.0, 2000.0], SQUARE),
                [255.0, 0.0, 0.0],
                1.0
            ),
            "past"
        );
    }

    #[test]
    fn a_third_colour_lays_its_strip_over_the_base() {
        const CASES: &[(usize, usize, f64)] = &[(0, 5, 3.0), (32, 5, 515.0), (62, 11, 999.9)];
        let (two, three) = (light(&[RED, BLUE]), light(&[RED, BLUE, GREEN]));
        let Fill::Blend { overlay, .. } = &three else {
            panic!("a blend: {three:?}");
        };
        for &(strip, stop, x) in CASES {
            let down = f64::from(u8::try_from(stop).expect("a stop")) / 11.0;
            let at = [x, 1000.0 * down];
            let expected = overlay[strip][stop].over(two.sample(at, SQUARE));
            assert!(
                same(three.sample(at, SQUARE), expected),
                "strip {strip} stop {stop}"
            );
        }
    }

    #[test]
    fn the_right_edge_belongs_to_the_last_strip() {
        let three = light(&[RED, BLUE, GREEN]);
        let size = [640.0, 400.0];
        assert_eq!(
            three.sample([640.0, 200.0], size),
            three.sample([639.999_999_9, 200.0], size)
        );
    }
}
