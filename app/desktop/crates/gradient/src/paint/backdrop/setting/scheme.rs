use crate::color::rgb::CHANNELS;

const LIGHT_UNDERLAY: f64 = 255.0;
const DARK_UNDERLAY: f64 = 19.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Scheme {
    Light,
    Dark,
}

impl Scheme {
    pub(crate) fn composite(
        self,
        rgb: [f64; CHANNELS],
        alpha: f64,
    ) -> [f64; CHANNELS] {
        let underlay = match self {
            Self::Light => LIGHT_UNDERLAY,
            Self::Dark => DARK_UNDERLAY,
        };
        rgb.map(|channel| channel * alpha + underlay * (1.0 - alpha))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_scheme_paints_over_its_own_underlay() {
        const CASES: &[(Scheme, f64, f64)] = &[
            (Scheme::Light, 0.0, 255.0),
            (Scheme::Dark, 0.0, 19.0),
            (Scheme::Dark, 0.5, 59.5),
            (Scheme::Light, 1.0, 100.0),
        ];
        for &(scheme, alpha, expected) in CASES {
            let [red, ..] = scheme.composite([100.0; 3], alpha);
            assert!((red - expected).abs() < 1e-9, "{scheme:?} {alpha}: {red}");
        }
    }
}
