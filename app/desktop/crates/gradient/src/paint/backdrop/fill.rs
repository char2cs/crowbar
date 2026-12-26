use crate::color::rgb::Rgba;
use crate::paint::backdrop::sampler::Sampler;

#[derive(Debug, Clone, PartialEq)]
pub enum Fill {
    Solid(Rgba),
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
        Sampler::new(self, size).at(at)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::gradient::fill;
    use crate::paint::backdrop::{Backing, Conditions, Scheme};
    use crate::test_support::{near, theme};

    const RED: [u8; 3] = [255, 0, 0];
    const BLUE: [u8; 3] = [0, 0, 255];
    const GREEN: [u8; 3] = [0, 255, 0];
    const SQUARE: [f64; 2] = [1000.0, 1000.0];

    fn light(dots: &[[u8; 3]]) -> Fill {
        let conditions = Conditions::new(Scheme::Light, Backing::Translucent);
        fill(&theme(dots, 0.5), conditions)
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
    fn a_fading_stop_mixes_by_its_alpha_and_the_ends_hold() {
        const CASES: &[(f64, f64, f64)] = &[(500.0, 255.0, 0.5), (-1000.0, 255.0, 1.0)];
        let fade = Fill::Blend {
            base: vec![
                Rgba::new([255.0, 0.0, 0.0], 1.0),
                Rgba::new([0.0, 0.0, 255.0], 0.0),
            ],
            overlay: Vec::new(),
        };
        for &(at, red, alpha) in CASES {
            let found = fade.sample([at, at], SQUARE);
            assert!(near(found, [red, 0.0, 0.0], alpha), "{at}: {found:?}");
        }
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
