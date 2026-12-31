use gpui::{Hsla, Rgba};
use sheet::{Color, Palette, Request, Scheme};
use ui::{Appearance, Surface, Theme, ThemeMode};

#[must_use]
pub fn look(theme: &Theme) -> Request {
    let palette = theme.palette(Surface::Window);
    let colors = Palette {
        surface: color(palette.popover()),
        raised: color(palette.card()),
        text: color(palette.foreground()),
        quiet: color(palette.muted_foreground()),
        accent: color(palette.primary()),
        danger: color(palette.destructive()),
    };
    let scheme = scheme(theme);
    Request::Look { scheme, colors }
}

fn scheme(theme: &Theme) -> Scheme {
    if theme.mode() == ThemeMode::System {
        return Scheme::Auto;
    }
    match theme.appearance() {
        Appearance::Light => Scheme::Light,
        Appearance::Dark => Scheme::Dark,
    }
}

fn color(color: Hsla) -> Color {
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
    use super::*;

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
