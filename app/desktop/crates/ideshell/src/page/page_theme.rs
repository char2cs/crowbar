use gpui::Hsla;
use protocol::ThemeTokens;
use ui::{Appearance, Surface, Theme};

const THEME_TYPE: &str = "theme-type";
const RADIUS: &str = "radius";
const FONT: &str = "font";
const FONT_MONO: &str = "font-mono";
const FONT_HEADING: &str = "font-heading";
const UI_SCALE: &str = "app-ui-scale";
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

pub fn tokens_of(theme: Theme) -> protocol::Result<ThemeTokens> {
    let window = theme.palette(Surface::Window);
    let colours = [
        ("primary", window.primary()),
        ("primary-foreground", window.primary_foreground()),
        ("secondary-foreground", window.secondary_foreground()),
        ("pane-background", window.pane_chrome_bg()),
        ("surface", theme.page_color()),
        ("raised", window.card()),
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
        .with(FONT, format!("\"{}\", sans-serif", theme.ui_family()))?
        .with(FONT_MONO, format!("\"{}\", monospace", theme.mono_family()))?
        .with(
            FONT_HEADING,
            format!("\"{}\", serif", theme.heading_family()),
        )?
        .with(UI_SCALE, theme.ui_scale().to_string())?;
    colours
        .into_iter()
        .try_fold(named, |tokens, (name, color)| {
            tokens.with(name, css_of(color))
        })
}

#[must_use]
pub fn color_scheme(theme: Theme) -> webview::ColorScheme {
    match theme.appearance() {
        Appearance::Light => webview::ColorScheme::Light,
        Appearance::Dark => webview::ColorScheme::Dark,
    }
}

#[must_use]
pub fn surface_color(theme: Theme) -> webview::Color {
    let background = theme.palette(Surface::Window).pane_background();
    page_color(gpui::Rgba::from(background))
}

#[must_use]
pub fn page_color(color: gpui::Rgba) -> webview::Color {
    let [red, green, blue, alpha] = u32::from(color).to_be_bytes();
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
            let color = surface_color(theme);
            (color.red, color.green, color.blue, color.alpha)
        };
        assert_eq!(rgb(light), (0xfc, 0xfc, 0xfa, 255), "light");
        assert_eq!(rgb(dark), (0x1c, 0x1c, 0x1a, 255), "dark");
    }

    #[test]
    fn the_tokens_are_the_css_variables_the_pane_page_reads() {
        let tokens = tokens_of(
            Theme::default()
                .with_mode(ThemeMode::Light)
                .with_mono_family("Fira Code")
                .with_heading_family("Lora"),
        )
        .unwrap();
        let cases = [
            ("theme-type", "light"),
            ("primary", "#606c38"),
            ("primary-foreground", "#ffffff"),
            ("secondary-foreground", "#ffffff"),
            ("pane-background", "#fcfcfa"),
            ("surface", "#fcfcfa"),
            ("raised", "#ffffff"),
            ("border", "#0000001a"),
            ("positive", "#4e7a36"),
            ("negative", "#b8422c"),
            ("warning", "#d9a441"),
            ("muted", "#6a6a65"),
            ("neutral", "#1b1b19"),
            ("accent", "#606c38"),
            ("radius", "10px"),
            ("font", "\"Cal Sans UI\", sans-serif"),
            ("font-mono", "\"Fira Code\", monospace"),
            ("font-heading", "\"Lora\", serif"),
            ("editor-selection", "#606c3833"),
            ("brand", "#606c38"),
            ("app-ui-scale", "1"),
        ];
        for (name, value) in cases {
            assert_eq!(tokens.get(name), Some(value), "{name}");
        }
        assert_eq!(tokens.len(), cases.len(), "nothing else is sent");
    }

    #[test]
    fn a_larger_ui_font_size_reaches_the_pages_as_their_scale() {
        let tokens = tokens_of(Theme::default().with_ui_font_size(24.0)).unwrap();
        assert_eq!(tokens.get("app-ui-scale"), Some("1.6"));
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

    type Solid = (ThemeMode, ui::Vibrancy, f32, [&'static str; 2]);
    const SOLID: [Solid; 6] = [
        (
            ThemeMode::Light,
            ui::Vibrancy::None,
            0.6,
            ["#fcfcfa", "#ffffff"],
        ),
        (
            ThemeMode::Light,
            ui::Vibrancy::Translucent,
            0.6,
            ["#fcfcfa", "#ffffff"],
        ),
        (
            ThemeMode::Light,
            ui::Vibrancy::Veiled,
            1.0,
            ["#fcfcfa", "#ffffff"],
        ),
        (
            ThemeMode::Dark,
            ui::Vibrancy::Veiled,
            1.0,
            ["#1c1c1a", "#262624"],
        ),
        (
            ThemeMode::Light,
            ui::Vibrancy::Veiled,
            0.6,
            ["#acc0d3", "#e6ecf2"],
        ),
        (
            ThemeMode::Dark,
            ui::Vibrancy::Veiled,
            0.6,
            ["#253a4d", "#324557"],
        ),
    ];

    #[test]
    fn what_is_solid_has_the_color_of_the_space_only_under_a_veil() {
        for (mode, vibrancy, alpha, want) in SOLID {
            let ground = gpui::rgb(0x0033_6699);
            let tint = ui::SpaceTint::of(ground, Appearance::Light);
            let theme = Theme::default()
                .with_mode(mode)
                .with_vibrancy(vibrancy)
                .with_tint(tint.with_solid(ground).with_pane_alpha(alpha));
            let tokens = tokens_of(theme).unwrap();
            let found = ["surface", "raised"].map(|name| tokens.get(name));
            assert_eq!(found, want.map(Some), "{mode:?} {vibrancy:?} {alpha}");
        }
    }
}
