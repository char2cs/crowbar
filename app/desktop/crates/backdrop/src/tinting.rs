use gpui::Rgba;
use gradient::{Backing, Conditions, Fill, Rgb, Scheme, SpaceTheme, Tint};
use ui::{Appearance, SpaceTint, Theme, Vibrancy, single_precision};

use crate::backdrop::color_of;

const BYTE: f64 = 255.0;

pub fn conditions_of(theme: &Theme) -> Conditions {
    let scheme = match theme.appearance() {
        Appearance::Light => Scheme::Light,
        Appearance::Dark => Scheme::Dark,
    };
    let backing = match theme.vibrancy() {
        Vibrancy::None | Vibrancy::Veiled => Backing::Opaque,
        Vibrancy::Translucent => Backing::Translucent,
    };
    Conditions::new(scheme, backing)
}

pub fn solved(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> SpaceTint {
    let tint = tint_of(&Tint::of(theme, conditions));
    if is_bare(theme) && conditions.backing() == Backing::Opaque {
        return tint.with_pane_alpha(1.0);
    }
    tint
}

fn is_bare(theme: &SpaceTheme) -> bool {
    theme.color_count() == 0 && theme.texture().step() == 0
}

pub fn ground_of(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> Rgba {
    let blank = theme.color_count() == 0 && conditions.backing() == Backing::Opaque;
    match gradient::fill(theme, conditions) {
        Fill::Solid(drawn) if blank => color_of(drawn),
        Fill::Solid(_) | Fill::Blend { .. } => rgba_of(Tint::of(theme, conditions).solid()),
    }
}

pub(crate) fn tint_of(tint: &Tint) -> SpaceTint {
    let chrome = match tint.chrome() {
        Scheme::Light => Appearance::Light,
        Scheme::Dark => Appearance::Dark,
    };
    let themed = SpaceTint::of(rgba_of(tint.accent()), chrome)
        .with_solid(rgba_of(tint.solid()))
        .with_pane_alpha(single_precision(tint.pane_alpha()));
    let Some((ink, muted)) = tint.ink().zip(tint.muted()) else {
        return themed;
    };
    let space = *tint;
    themed
        .with_ink(color_of(ink))
        .with_muted_alpha(single_precision(muted.alpha()))
        .with_signals(move |color| single_precision(space.legible_share(channels_of(color))))
}

fn channels_of(color: Rgba) -> gradient::Rgba {
    let channels = [color.r, color.g, color.b].map(|channel| f64::from(channel) * BYTE);
    gradient::Rgba::new(channels, f64::from(color.a))
}

fn rgba_of(color: Rgb) -> Rgba {
    color_of(gradient::Rgba::new(color.channels().map(f64::from), 1.0))
}

#[cfg(test)]
mod tests {
    use gpui::Hsla;
    use ui::Surface;

    use super::*;

    fn preset_theme(index: usize) -> SpaceTheme {
        let preset = gradient::pages().first().and_then(|page| page.get(index));
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset.expect("a preset"));
        theme
    }

    fn hsla_of(color: Rgb) -> Hsla {
        let [r, g, b] = color.channels().map(|channel| f32::from(channel) / 255.0);
        Hsla::from(Rgba { r, g, b, a: 1.0 })
    }

    type Case = (Appearance, Vibrancy, Scheme, Backing);

    const CASES: &[Case] = &[
        (
            Appearance::Light,
            Vibrancy::None,
            Scheme::Light,
            Backing::Opaque,
        ),
        (
            Appearance::Dark,
            Vibrancy::Translucent,
            Scheme::Dark,
            Backing::Translucent,
        ),
        (
            Appearance::Light,
            Vibrancy::Veiled,
            Scheme::Light,
            Backing::Opaque,
        ),
    ];

    #[test]
    fn the_window_s_look_gives_the_conditions() {
        for &(appearance, vibrancy, scheme, backing) in CASES {
            let mode = match appearance {
                Appearance::Light => ui::ThemeMode::Light,
                Appearance::Dark => ui::ThemeMode::Dark,
            };
            let theme = Theme::default().with_mode(mode).with_vibrancy(vibrancy);
            let found = conditions_of(&theme);
            assert_eq!(
                (found.scheme(), found.backing()),
                (scheme, backing),
                "{appearance:?}"
            );
        }
    }

    #[test]
    fn a_page_in_the_sidebar_stands_on_the_blank_window_or_on_the_tint_s_solid() {
        let blank = [(Scheme::Light, 233.0), (Scheme::Dark, 19.0)];
        for (scheme, shade) in blank {
            let opaque = Conditions::new(scheme, Backing::Opaque);
            let translucent = Conditions::new(scheme, Backing::Translucent);
            let plain = SpaceTheme::default();
            let drawn = color_of(gradient::Rgba::new([shade; 3], 1.0));
            assert_eq!(ground_of(&plain, opaque), drawn, "{scheme:?}");
            let solid = |theme, conditions| rgba_of(Tint::of(theme, conditions).solid());
            assert_eq!(
                ground_of(&plain, translucent),
                solid(&plain, translucent),
                "{scheme:?}"
            );
            let coloured = preset_theme(0);
            assert_eq!(
                ground_of(&coloured, opaque),
                solid(&coloured, opaque),
                "{scheme:?}"
            );
        }
    }

    #[test]
    fn a_tint_carries_the_space_s_colours_into_the_palettes() {
        let dark = Conditions::new(Scheme::Light, Backing::Opaque);
        let theme = preset_theme(0);
        let space = Tint::of(&theme, dark);
        let themed = Theme::default()
            .with_vibrancy(Vibrancy::Translucent)
            .with_tint(tint_of(&space));
        let window = themed.palette(Surface::Window);
        let chrome = themed.palette(Surface::Chrome);
        assert_eq!(window.primary(), hsla_of(space.accent()), "accent");
        let ink = space.ink().expect("a tinted space has ink");
        let [red, ..] = ink.channels();
        let written = Rgba::from(chrome.foreground()).r;
        assert!((f64::from(written) * 255.0 - red).abs() < 0.6, "ink");
        assert_eq!(chrome.sidebar_solid(), hsla_of(space.solid()), "solid");
        let muted = space.muted().expect("a tinted space has muted ink");
        let faded = f64::from(chrome.muted_foreground().a);
        assert!((faded - muted.alpha()).abs() < 1e-6, "muted");
        let alpha = f64::from(window.pane_chrome_bg().a);
        assert!((alpha - space.pane_alpha()).abs() < 1e-6, "pane alpha");
    }

    fn veil(theme: &SpaceTheme) -> f32 {
        let light = Theme::default().with_mode(ui::ThemeMode::Light);
        let installed = light.with_vibrancy(Vibrancy::Veiled);
        let worn = installed.with_tint(solved(theme, conditions_of(&installed)));
        worn.palette(Surface::Ground).pane_chrome_bg().a
    }

    #[test]
    fn a_space_without_colors_or_texture_has_no_veil_to_look_through() {
        let plain = SpaceTheme::default();
        let mut strong = plain.clone();
        strong.set_opacity(0.8);
        let mut grainy = plain.clone();
        grainy.texture_mut().turn_to(1.0, 0.0);
        let cases = [
            (plain, 1.0),
            (strong, 1.0),
            (grainy, 0.757),
            (preset_theme(0), 0.757),
        ];
        for (theme, alpha) in cases {
            let found = veil(&theme);
            assert!((found - alpha).abs() < 0.001, "{theme:?}: {found}");
        }
    }
}
