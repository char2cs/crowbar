use gpui::Hsla;
use slotview::Tone;
use ui::Palette;

#[must_use]
pub fn tone_color(
    tone: Tone,
    palette: &Palette,
) -> Hsla {
    match tone {
        Tone::Neutral => palette.foreground(),
        Tone::Muted => palette.muted_foreground(),
        Tone::Positive => palette.success(),
        Tone::Negative => palette.destructive(),
        Tone::Warning => palette.warning(),
        Tone::Accent => palette.pane_accent(),
    }
}

#[cfg(test)]
mod tests {
    use ui::{Surface, Theme, ThemeMode};

    use super::*;

    fn expected(palette: &Palette) -> [(Tone, Hsla); 6] {
        [
            (Tone::Neutral, palette.foreground()),
            (Tone::Muted, palette.muted_foreground()),
            (Tone::Positive, palette.success()),
            (Tone::Negative, palette.destructive()),
            (Tone::Warning, palette.warning()),
            (Tone::Accent, palette.pane_accent()),
        ]
    }

    #[test]
    fn each_tone_maps_to_its_palette_token_in_both_modes() {
        let cases = [ThemeMode::Light, ThemeMode::Dark]
            .into_iter()
            .flat_map(|mode| {
                let palette = Theme::default().with_mode(mode).palette(Surface::Window);
                expected(&palette).map(|(tone, color)| (mode, palette, tone, color))
            });
        for (mode, palette, tone, color) in cases {
            assert_eq!(tone_color(tone, &palette), color, "{mode:?} {tone:?}");
        }
    }
}
