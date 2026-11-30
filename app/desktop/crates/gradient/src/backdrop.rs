mod axis;
mod backing;
mod conditions;
mod fill;
mod raster;
mod sampler;
mod scheme;
mod sidebar_side;
mod strength;

pub use backing::Backing;
pub use conditions::Conditions;
pub use fill::Fill;
pub use raster::Raster;
pub use scheme::Scheme;
pub use sidebar_side::SidebarSide;
pub use strength::Strength;

use crate::rgb::Rgb;

const LIGHT_UNDER: Rgb = Rgb::new(220, 218, 214);
const DARK_UNDER: Rgb = Rgb::new(44, 40, 38);

pub(crate) fn nominal_under(scheme: Scheme) -> Rgb {
    match scheme {
        Scheme::Light => LIGHT_UNDER,
        Scheme::Dark => DARK_UNDER,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::rgb::contrast_ratio;

    #[test]
    fn each_scheme_s_ink_reads_on_the_ground_assumed_for_it() {
        let cases = [(Scheme::Light, 0), (Scheme::Dark, 255)];
        for (scheme, ink) in cases {
            let ratio = contrast_ratio(Rgb::from([ink; 3]), nominal_under(scheme));
            assert!(ratio >= 4.5, "{scheme:?}: {ratio}");
        }
    }
}
