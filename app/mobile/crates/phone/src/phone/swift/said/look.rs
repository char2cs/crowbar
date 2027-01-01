use gpui::{Hsla, Rgba};
use sheet::{Color, Palette, Request};
use ui::{Surface, Theme};

use crate::phone::panel::mode::scheme_of;

#[must_use]
pub fn look(theme: &Theme) -> Request {
    let palette = theme.palette(Surface::Window);
    let colors = Palette {
        surface: color(palette.popover()),
        raised: color(palette.card()),
        text: color(palette.foreground()),
        quiet: color(palette.muted_foreground()),
        accent: color(palette.primary()),
        on_accent: color(palette.primary_foreground()),
        danger: color(palette.destructive()),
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
    use gradient::SpaceTheme;
    use sheet::Scheme;
    use ui::ThemeMode;
    use ui::testing::contrast_ratio;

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
}
