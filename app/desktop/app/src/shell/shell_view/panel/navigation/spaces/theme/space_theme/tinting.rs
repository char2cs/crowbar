use gpui::Rgba;
use gradient::{Backing, Conditions, Fill, Rgb, Scheme, SidebarSide, SpaceTheme, Tint};
use sidebar::DockSide;
use ui::{Appearance, SpaceTint, Theme, Vibrancy};

use crate::panes::surface::content::setting::single_precision::single_precision;
use crate::shell::window::frame::backdrop::color_of;

const BYTE: f64 = 255.0;

pub(crate) fn conditions_of(theme: &Theme) -> Conditions {
    let scheme = match theme.appearance() {
        Appearance::Light => Scheme::Light,
        Appearance::Dark => Scheme::Dark,
    };
    let backing = match theme.vibrancy() {
        Vibrancy::None => Backing::Opaque,
        Vibrancy::Translucent => Backing::Translucent,
    };
    Conditions::new(scheme, backing)
}

pub(crate) fn beside(
    theme: &Theme,
    sidebar: &sidebar::Preferences,
) -> Conditions {
    conditions_of(theme)
        .with_sidebar(side_of(sidebar.side))
        .with_sidebar_width(sidebar.width)
}

fn side_of(docked: DockSide) -> SidebarSide {
    match docked {
        DockSide::Left => SidebarSide::Left,
        DockSide::Right => SidebarSide::Right,
    }
}

pub(super) fn tint_of(tint: &Tint) -> SpaceTint {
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

pub(crate) fn solved(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> SpaceTint {
    tint_of(&Tint::of(theme, conditions))
}

pub(crate) fn ground_of(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> Rgba {
    let blank = theme.color_count() == 0 && conditions.backing() == Backing::Opaque;
    match gradient::fill(theme, conditions) {
        Fill::Solid(drawn) if blank => color_of(drawn),
        Fill::Solid(_) | Fill::Blend { .. } => rgba_of(Tint::of(theme, conditions).solid()),
    }
}

pub(super) fn crossfaded_ground(
    theme: &SpaceTheme,
    other: Option<&(SpaceTheme, f32)>,
    conditions: Conditions,
) -> Rgba {
    let ground = ground_of(theme, conditions);
    let Some((other, come)) = other else {
        return ground;
    };
    mixed(ground_of(other, conditions), ground, *come)
}

fn mixed(
    from: Rgba,
    to: Rgba,
    share: f32,
) -> Rgba {
    let step = |from: f32, to: f32| (to - from).mul_add(share, from);
    Rgba {
        r: step(from.r, to.r),
        g: step(from.g, to.g),
        b: step(from.b, to.b),
        a: step(from.a, to.a),
    }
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
    use ui::Surface;

    use super::super::tests::{hsla_of, preset_theme};
    use super::*;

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
    fn a_mix_starts_on_the_one_colour_and_lands_on_the_other() {
        let grey = |shade: f32| Rgba {
            r: shade,
            g: shade,
            b: shade,
            a: 1.0,
        };
        for (share, shade) in [(0.0, 0.0), (0.5, 0.25), (1.0, 0.5)] {
            assert_eq!(mixed(grey(0.0), grey(0.5), share), grey(shade), "{share}");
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
}
