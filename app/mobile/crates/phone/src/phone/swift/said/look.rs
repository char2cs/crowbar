use gpui::{Hsla, Rgba};
use sheet::{Color, Palette, Request};
use ui::{Surface, Theme};

use crate::phone::panel::mode::scheme_of;

#[must_use]
pub fn look(theme: &Theme) -> Request {
    let palette = theme.palette(Surface::Ground);
    let colors = Palette {
        surface: color(theme.ground_color()),
        raised: color(palette.card()),
        text: color(palette.foreground()),
        quiet: color(palette.muted_foreground()),
        accent: color(palette.primary()),
        on_accent: color(palette.primary_foreground()),
        danger: color(palette.destructive()),
        waiting: color(palette.warning()),
        positive: color(palette.success()),
        link: color(palette.pane_accent()),
    };
    let scheme = scheme_of(theme.mode());
    Request::Look { scheme, colors }
}

pub(crate) fn color(color: Hsla) -> Color {
    let Rgba { r, g, b, a } = color.into();
    Color {
        red: r,
        green: g,
        blue: b,
        alpha: a,
    }
}

#[cfg(test)]
mod tests {
    use backdrop::{conditions_of, solved};
    use gradient::{Point, SpaceTheme};
    use sheet::Scheme;
    use ui::testing::contrast_ratio;
    use ui::{ThemeMode, Vibrancy};

    use super::*;

    fn ink(color: Color) -> Hsla {
        let (r, g, b, a) = (color.red, color.green, color.blue, color.alpha);
        Rgba { r, g, b, a }.into()
    }

    fn reads(theme: &Theme) -> f32 {
        let Request::Look { colors, .. } = look(theme) else {
            return 0.0;
        };
        contrast_ratio(ink(colors.on_accent), ink(colors.accent))
    }

    #[test]
    fn the_words_of_a_main_button_can_be_read_on_it() {
        const READS: f32 = 4.5;
        let modes = [ThemeMode::Light, ThemeMode::Dark];
        let presets = gradient::pages().iter().flatten();
        for (preset, mode) in presets.flat_map(|it| modes.map(|mode| (it, mode))) {
            let plain = Theme::default().with_mode(mode);
            let plain = plain.with_vibrancy(Vibrancy::Veiled);
            let mut space = SpaceTheme::default();
            space.field_mut().apply(preset);
            let own = plain.with_tint(solved(&space, conditions_of(&plain)));
            let ratios = [&plain, &own].map(reads);
            assert!(
                ratios.iter().all(|ratio| *ratio >= READS),
                "{mode:?} {preset:?}: {ratios:?}"
            );
        }
    }

    #[test]
    fn a_sheet_wears_the_colors_of_the_app() {
        for (mode, want) in [
            (ThemeMode::Light, Scheme::Light),
            (ThemeMode::Dark, Scheme::Dark),
            (ThemeMode::System, Scheme::Auto),
        ] {
            let theme = Theme::default().with_mode(mode);
            let said = look(&theme);
            assert!(
                matches!(said, Request::Look { scheme, colors } if scheme == want && colors.surface != colors.text),
                "{mode:?}"
            );
        }
    }

    fn of_one_color(dot: Option<Point>) -> SpaceTheme {
        let mut space = SpaceTheme::default();
        space.set_opacity(0.55);
        if let Some(dot) = dot {
            space.field_mut().place(dot);
        }
        space
    }

    fn surface_of(theme: &Theme) -> Color {
        match look(theme) {
            Request::Look { colors, .. } => colors.surface,
            _ => color(gpui::black()),
        }
    }

    #[test]
    fn a_sheet_has_the_color_of_the_page_it_lies_on() {
        const GREEN: Point = Point::new(179.0, 233.0);
        const CASES: [(Option<Point>, u32); 2] = [(None, 0x00fc_fcfa), (Some(GREEN), 0x00ee_f4e4)];
        let light = Theme::default().with_mode(ThemeMode::Light);
        let light = light.with_vibrancy(Vibrancy::Veiled);
        for (dot, want) in CASES {
            let space = of_one_color(dot);
            let worn = light.with_tint(solved(&space, conditions_of(&light)));
            let found = ink(surface_of(&worn));
            let rgb = Rgba::from(found);
            assert_eq!(u32::from(rgb) >> u8::BITS, want, "{dot:?}");
        }
    }
}
