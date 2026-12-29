use gpui::Hsla;
use ui::{Appearance, Palette, Surface, Theme};

use settings::Tone;

pub(crate) fn tone_color(
    tone: Tone,
    palette: &Palette,
) -> Hsla {
    match tone {
        Tone::Neutral => palette.muted_foreground(),
        Tone::Success => palette.success(),
        Tone::Warning => palette.warning(),
        Tone::Error => palette.destructive(),
        Tone::Pending => palette.info(),
    }
}

pub(crate) fn tone_ink(
    tone: Tone,
    theme: &Theme,
) -> Hsla {
    let palette = theme.palette(Surface::Window);
    match (tone, theme.appearance()) {
        (Tone::Warning, Appearance::Light) => palette.warning_foreground(),
        _ => tone_color(tone, &palette),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_tone_maps_to_its_palette_token() {
        let palette = &Theme::default().palette(Surface::Window);
        assert_eq!(
            tone_color(Tone::Neutral, palette),
            palette.muted_foreground()
        );
        assert_eq!(tone_color(Tone::Success, palette), palette.success());
        assert_eq!(tone_color(Tone::Warning, palette), palette.warning());
        assert_eq!(tone_color(Tone::Error, palette), palette.destructive());
        assert_eq!(tone_color(Tone::Pending, palette), palette.info());
    }
    #[test]
    fn a_warning_is_written_in_the_ink_that_reads_on_each_ground() {
        use ui::ThemeMode;
        let light = Theme::default().with_mode(ThemeMode::Light);
        let dark = Theme::default().with_mode(ThemeMode::Dark);
        let ink = |theme: &Theme| tone_ink(Tone::Warning, theme);
        assert_eq!(
            ink(&light),
            light.palette(Surface::Window).warning_foreground()
        );
        assert_eq!(ink(&dark), dark.palette(Surface::Window).warning());
        assert_eq!(
            tone_ink(Tone::Error, &light),
            light.palette(Surface::Window).destructive()
        );
    }
}
