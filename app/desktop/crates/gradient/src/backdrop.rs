mod axis;
mod backing;
mod conditions;
mod fill;
mod raster;
mod sampler;
mod scheme;
mod strength;

pub use backing::Backing;
pub use conditions::Conditions;
pub use fill::Fill;
pub use raster::Raster;
pub use scheme::Scheme;
pub use strength::Strength;

use crate::rgb::{CHANNELS, Rgba};

const LIGHT_BASE: [f64; CHANNELS] = [236.0, 236.0, 234.0];
const DARK_BASE: [f64; CHANNELS] = [30.0; CHANNELS];
const LIGHT_BASE_ALPHA: f64 = 184.0 / 255.0;
const DARK_BASE_ALPHA: f64 = 168.0 / 255.0;

pub fn base_tint(scheme: Scheme) -> Rgba {
    match scheme {
        Scheme::Light => Rgba::new(LIGHT_BASE, LIGHT_BASE_ALPHA),
        Scheme::Dark => Rgba::new(DARK_BASE, DARK_BASE_ALPHA),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::near;

    type Wash = (Scheme, [f64; 3], f64);

    #[test]
    fn the_base_tint_is_a_wash_of_the_scheme() {
        const CASES: &[Wash] = &[
            (Scheme::Light, [236.0, 236.0, 234.0], 184.0 / 255.0),
            (Scheme::Dark, [30.0, 30.0, 30.0], 168.0 / 255.0),
        ];
        for &(scheme, channels, alpha) in CASES {
            assert!(near(base_tint(scheme), channels, alpha), "{scheme:?}");
        }
    }
}
