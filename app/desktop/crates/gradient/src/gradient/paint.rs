use crate::color::rgb::{CHANNELS, Rgba};
use crate::paint::backdrop::{Backing, Conditions, Scheme, Strength};

#[derive(Debug, Clone, Copy)]
pub(crate) struct Paint {
    scheme: Scheme,
    layer: f64,
    veil: f64,
}

impl Paint {
    pub(crate) fn of(
        conditions: Conditions,
        opacity: f64,
    ) -> Self {
        let strength = Strength::of(opacity, conditions.backing());
        let (layer, veil) = match conditions.backing() {
            Backing::Translucent => (strength.translucent_alpha(), strength.window_alpha()),
            Backing::Opaque => (strength.layer_alpha(), 1.0),
        };
        Self {
            scheme: conditions.scheme(),
            layer,
            veil,
        }
    }

    pub(crate) fn exact(
        self,
        rgb: [f64; CHANNELS],
    ) -> [f64; CHANNELS] {
        self.scheme.composite(rgb, self.layer)
    }

    pub(crate) fn stop(
        self,
        rgb: [f64; CHANNELS],
    ) -> Rgba {
        Rgba::new(self.exact(rgb).map(f64::round), self.veil)
    }

    pub(crate) fn veiled(
        self,
        alpha: f64,
    ) -> f64 {
        self.veil * alpha
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::near;

    #[test]
    fn a_stop_is_the_colour_over_the_underlay_seen_through_the_window() {
        let conditions = Conditions::new(Scheme::Light, Backing::Translucent);
        let paint = Paint::of(conditions, 0.5);
        let stop = paint.stop([242.0, 234.0, 228.0]);
        assert!(near(stop, [244.0, 237.0, 232.0], 0.454), "{stop:?}");
        let exact = paint.exact([242.0, 234.0, 228.0]);
        assert!((exact[0] - 243.8876).abs() < 0.001, "{exact:?}");
        assert!((paint.veiled(0.5) - 0.227).abs() < 0.001, "veiled");
    }
}
