use gpui::Hsla;
use protocol::ThemeTokens;
use ui::{Appearance, Surface, Theme};

const THEME_TYPE: &str = "theme-type";
const RADIUS: &str = "radius";
const FONT: &str = "font";
const HALF_STEP: f32 = 0.5 / 255.0;

fn type_name(appearance: Appearance) -> &'static str {
    match appearance {
        Appearance::Light => "light",
        Appearance::Dark => "dark",
    }
}

fn css_of(color: Hsla) -> String {
    let exact = gpui::Rgba::from(color);
    let nudged = |channel: f32| (channel + HALF_STEP).min(1.0);
    let packed = u32::from(gpui::Rgba {
        r: nudged(exact.r),
        g: nudged(exact.g),
        b: nudged(exact.b),
        a: nudged(exact.a),
    });
    let [.., alpha] = packed.to_be_bytes();
    if alpha == u8::MAX {
        return format!("#{:06x}", packed >> u8::BITS);
    }
    format!("#{packed:08x}")
}

pub(crate) fn tokens_of(theme: Theme) -> protocol::Result<ThemeTokens> {
    let window = theme.palette(Surface::Window);
    let colours = [
        ("primary", window.primary()),
        ("primary-foreground", window.primary_foreground()),
        ("secondary-foreground", window.secondary_foreground()),
        ("pane-background", window.pane_chrome_bg()),
        ("surface", window.pane_background()),
        ("border", window.border()),
        ("positive", window.success()),
        ("negative", window.destructive()),
        ("warning", window.warning()),
        ("muted", window.muted_foreground()),
        ("neutral", window.foreground()),
        ("accent", window.pane_accent()),
        ("editor-selection", window.editor_selection()),
        ("brand", window.pane_accent()),
    ];
    let named = ThemeTokens::default()
        .with(THEME_TYPE, type_name(theme.appearance()))?
        .with(RADIUS, format!("{}px", f32::from(ui::radius::LG)))?
        .with(FONT, format!("\"{}\", sans-serif", theme.ui_family()))?;
    colours
        .into_iter()
        .try_fold(named, |tokens, (name, color)| {
            tokens.with(name, css_of(color))
        })
}

pub(crate) fn color_scheme(theme: Theme) -> webview::ColorScheme {
    match theme.appearance() {
        Appearance::Light => webview::ColorScheme::Light,
        Appearance::Dark => webview::ColorScheme::Dark,
    }
}

pub(crate) fn surface_color(
    theme: Theme,
    surface: Surface,
) -> webview::Color {
    let palette = theme.palette(surface);
    let ground = match surface {
        Surface::Window => palette.pane_background(),
        Surface::Chrome => palette.sidebar_solid(),
    };
    let rgba = gpui::Rgba::from(ground);
    let [red, green, blue, alpha] = u32::from(rgba).to_be_bytes();
    webview::Color {
        red,
        green,
        blue,
        alpha,
    }
}

#[cfg(test)]
mod tests {
    use ui::ThemeMode;

    use super::*;

    #[test]
    fn the_surface_colour_is_the_pane_background_of_the_resolved_mode() {
        let light = Theme::default().with_mode(ThemeMode::Light);
        let dark = Theme::default().with_mode(ThemeMode::Dark);
        let rgb = |theme| {
            let color = surface_color(theme, Surface::Window);
            (color.red, color.green, color.blue, color.alpha)
        };
        assert_eq!(rgb(light), (0xfc, 0xfc, 0xfa, 255), "light");
        assert_eq!(rgb(dark), (0x1c, 0x1c, 0x1a, 255), "dark");
        let column = surface_color(light, Surface::Chrome);
        let column = (column.red, column.green, column.blue, column.alpha);
        assert_eq!(column, (0xf0, 0xf0, 0xf4, 255), "the sidebar");
    }

    #[test]
    fn the_tokens_are_the_css_variables_the_pane_page_reads() {
        let tokens = tokens_of(Theme::default().with_mode(ThemeMode::Light)).unwrap();
        let cases = [
            ("theme-type", "light"),
            ("primary", "#606c38"),
            ("primary-foreground", "#ffffff"),
            ("secondary-foreground", "#ffffff"),
            ("pane-background", "#fcfcfa"),
            ("surface", "#fcfcfa"),
            ("border", "#0000001a"),
            ("positive", "#4e7a36"),
            ("negative", "#b8422c"),
            ("warning", "#d9a441"),
            ("muted", "#6a6a65"),
            ("neutral", "#1b1b19"),
            ("accent", "#606c38"),
            ("radius", "10px"),
            ("font", "\"Cal Sans UI\", sans-serif"),
            ("editor-selection", "#606c3833"),
            ("brand", "#606c38"),
        ];
        for (name, value) in cases {
            assert_eq!(tokens.get(name), Some(value), "{name}");
        }
        assert_eq!(tokens.len(), cases.len(), "nothing else is sent");
    }

    #[test]
    fn a_see_through_pane_colour_keeps_its_alpha() {
        let tint = ui::SpaceTint::of(gpui::rgb(0x0033_6699), Appearance::Light);
        let theme = Theme::default()
            .with_mode(ThemeMode::Light)
            .with_vibrancy(ui::Vibrancy::Translucent)
            .with_tint(tint.with_pane_alpha(0.6));
        let tokens = tokens_of(theme).unwrap();
        assert_eq!(
            (tokens.get("pane-background"), tokens.get("primary")),
            (Some("#fcfcfa99"), Some("#336699"))
        );
    }
}
