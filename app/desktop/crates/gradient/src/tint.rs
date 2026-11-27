use crate::backdrop::{Backing, Conditions, Scheme, Strength};
use crate::color_dot::ColorDot;
use crate::rgb::{Rgb, Rgba, blend, contrast_ratio, readable_on_white, titles};
use crate::space_theme::SpaceTheme;

const MOSS: Rgb = Rgb::new(96, 108, 56);
const LIGHT_SOLID: Rgb = Rgb::new(240, 240, 244);
const DARK_SOLID: Rgb = Rgb::new(23, 23, 26);
const TEXT_OPACITY: f64 = 0.9;
const DARK_MODE_BIAS: f64 = 0.3;
const LIGHT_PANE_FLOOR: f64 = 0.72;
const LIGHT_PANE_RISE: f64 = 0.18;
const DARK_PANE_FLOOR: f64 = 0.66;
const DARK_PANE_RISE: f64 = 0.24;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Tint {
    accent: Rgb,
    ink: Option<Rgba>,
    chrome: Scheme,
    solid: Rgb,
    pane_alpha: f64,
}

impl Tint {
    pub fn of(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) -> Self {
        let primary = theme.field().dots().first().copied().map(ColorDot::color);
        let dominant = primary.unwrap_or(MOSS);
        let strength = Strength::of(theme.opacity(), conditions.backing());
        let scheme = conditions.scheme();
        let untinted = Self {
            accent: readable_on_white(dominant),
            ink: None,
            chrome: scheme,
            solid: plain_solid(scheme),
            pane_alpha: pane_alpha(scheme, strength.share()),
        };
        if theme.color_count() == 0 {
            return untinted;
        }
        untinted.tinted(dominant, conditions, strength)
    }

    pub fn accent(self) -> Rgb {
        self.accent
    }

    pub fn ink(self) -> Option<Rgba> {
        self.ink
    }

    pub fn chrome(self) -> Scheme {
        self.chrome
    }

    pub fn solid(self) -> Rgb {
        self.solid
    }

    pub fn pane_alpha(self) -> f64 {
        self.pane_alpha
    }

    fn tinted(
        self,
        dominant: Rgb,
        conditions: Conditions,
        strength: Strength,
    ) -> Self {
        let layered = |scheme: Scheme| {
            Rgb::rounded(scheme.composite(dominant.exact(), strength.layer_alpha()))
        };
        let (background, bias) = match conditions.backing() {
            Backing::Translucent => (dominant, DARK_MODE_BIAS),
            Backing::Opaque => (layered(conditions.scheme()), 0.0),
        };
        let (on_light, on_dark) = titles(dominant);
        let chrome = readable_scheme(background, (on_light, on_dark), bias);
        let ink = match chrome {
            Scheme::Light => on_light,
            Scheme::Dark => on_dark,
        };
        Self {
            ink: Some(Rgba::new(ink.exact(), TEXT_OPACITY)),
            chrome,
            solid: layered(chrome),
            ..self
        }
    }
}

fn readable_scheme(
    background: Rgb,
    (on_light, on_dark): (Rgb, Rgb),
    bias: f64,
) -> Scheme {
    let light_text = blend(on_dark, background, TEXT_OPACITY);
    let dark_text = blend(on_light, background, TEXT_OPACITY - bias);
    if contrast_ratio(background, light_text) > contrast_ratio(background, dark_text) {
        return Scheme::Dark;
    }
    Scheme::Light
}

fn plain_solid(scheme: Scheme) -> Rgb {
    match scheme {
        Scheme::Light => LIGHT_SOLID,
        Scheme::Dark => DARK_SOLID,
    }
}

fn pane_alpha(
    scheme: Scheme,
    share: f64,
) -> f64 {
    let (floor, rise) = match scheme {
        Scheme::Light => (LIGHT_PANE_FLOOR, LIGHT_PANE_RISE),
        Scheme::Dark => (DARK_PANE_FLOOR, DARK_PANE_RISE),
    };
    floor + rise * (share * share)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::preset::{Preset, pages};
    use crate::rgb::byte;
    use crate::test_support::{near, theme};

    type Chrome = ([u8; 3], [Scheme; 4]);

    const FOUR: [Conditions; 4] = [
        Conditions::new(Scheme::Light, Backing::Translucent),
        Conditions::new(Scheme::Dark, Backing::Translucent),
        Conditions::new(Scheme::Light, Backing::Opaque),
        Conditions::new(Scheme::Dark, Backing::Opaque),
    ];

    const DARK_CHROME: &[Chrome] = {
        use Scheme::{Dark as D, Light as L};
        &[
            ([242, 234, 228], [L, L, L, D]),
            ([78, 58, 90], [D, D, L, D]),
            ([96, 108, 56], [D, D, L, D]),
            ([255, 133, 88], [L, L, L, D]),
            ([128, 128, 128], [D, D, L, D]),
            ([108, 186, 217], [L, L, L, D]),
            ([166, 114, 157], [D, D, L, D]),
            ([242, 94, 107], [L, L, L, D]),
        ]
    };

    fn tint(
        dot: [u8; 3],
        conditions: Conditions,
    ) -> Tint {
        Tint::of(&theme(&[dot], &[], 0.5), conditions)
    }

    #[test]
    fn the_chrome_scheme_follows_the_better_contrast() {
        for &(dot, expected) in DARK_CHROME {
            let found = FOUR.map(|conditions| tint(dot, conditions).chrome());
            assert_eq!(found, expected, "{dot:?}");
        }
    }

    #[test]
    fn a_dark_accent_gets_light_ink_on_a_dark_solid() {
        let found = tint([78, 58, 90], FOUR[0]);
        let ink = found.ink().expect("ink");
        assert!(near(ink, [234.0, 231.0, 235.0], 0.9), "{found:?}");
        assert_eq!(found.solid(), Rgb::new(37, 31, 41), "{found:?}");
        assert_eq!(found.accent(), Rgb::new(78, 58, 90), "{found:?}");
        assert!((found.pane_alpha() - 0.7488).abs() < 0.0001, "{found:?}");
    }

    #[test]
    fn an_opaque_light_window_gets_dark_ink() {
        let found = tint([96, 108, 56], FOUR[2]);
        let ink = found.ink().expect("ink");
        assert_eq!(found.chrome(), Scheme::Light, "{found:?}");
        assert!(near(ink, [12.0, 13.0, 7.0], 0.9), "{found:?}");
        assert_eq!(found.solid(), Rgb::new(201, 205, 187), "{found:?}");
    }

    #[test]
    fn the_pane_alpha_follows_the_scheme_and_a_pale_accent_darkens_for_white_text() {
        let found = tint([242, 234, 228], FOUR[1]);
        assert!((found.pane_alpha() - 0.6984).abs() < 0.0001, "{found:?}");
        assert_eq!(found.accent(), Rgb::new(114, 111, 109), "{found:?}");
    }

    #[test]
    fn no_colour_keeps_the_scheme_and_a_moss_accent() {
        const CASES: [Rgb; 4] = [
            Rgb::new(240, 240, 244),
            Rgb::new(23, 23, 26),
            Rgb::new(240, 240, 244),
            Rgb::new(23, 23, 26),
        ];
        for (conditions, solid) in FOUR.into_iter().zip(CASES) {
            let found = Tint::of(&SpaceTheme::default(), conditions);
            let kept = (found.chrome(), found.ink(), found.solid(), found.accent());
            let moss = Rgb::new(96, 108, 56);
            assert_eq!(
                kept,
                (conditions.scheme(), None, solid, moss),
                "{conditions:?}"
            );
        }
    }

    #[test]
    fn only_custom_colours_tint_as_moss() {
        let custom = Tint::of(&theme(&[], &["#ff0000"], 0.5), FOUR[0]);
        let moss = tint([96, 108, 56], FOUR[0]);
        assert_eq!(custom, moss);
    }

    fn contrast_on_solid(
        preset: &Preset,
        opacity: f64,
        conditions: Conditions,
    ) -> f64 {
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset);
        theme.set_opacity(opacity);
        let found = Tint::of(&theme, conditions);
        let ink = found.ink().expect("ink").channels().map(byte);
        contrast_ratio(Rgb::from(ink), found.solid())
    }

    #[test]
    fn every_preset_keeps_its_ink_readable_on_the_solid() {
        let cases = pages()
            .iter()
            .flatten()
            .flat_map(|preset| [0.30, 0.55, 0.8].map(|opacity| (preset, opacity)));
        for (preset, opacity) in cases {
            let worst = FOUR
                .map(|conditions| contrast_on_solid(preset, opacity, conditions))
                .into_iter()
                .fold(f64::MAX, f64::min);
            assert!(worst >= 4.0, "{preset:?} at {opacity}: {worst}");
        }
    }
}
