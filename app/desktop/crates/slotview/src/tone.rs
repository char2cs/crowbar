use gpui::Hsla;
use serde::Deserialize;
use ui::Palette;

#[derive(Clone, Copy, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "kebab-case")]
pub enum Tone {
    Neutral,
    Muted,
    Positive,
    Negative,
    Warning,
    Accent,
}

impl Tone {
    pub fn color(
        self,
        palette: &Palette,
    ) -> Hsla {
        match self {
            Self::Neutral => palette.foreground(),
            Self::Muted => palette.muted_foreground(),
            Self::Positive => palette.success(),
            Self::Negative => palette.destructive(),
            Self::Warning => palette.warning(),
            Self::Accent => palette.pane_accent(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use ui::{Surface, Theme};

    #[test]
    fn each_tone_maps_to_its_palette_token() {
        let palette = Theme::default().palette(Surface::Window);
        let cases = [
            (Tone::Neutral, palette.foreground()),
            (Tone::Muted, palette.muted_foreground()),
            (Tone::Positive, palette.success()),
            (Tone::Negative, palette.destructive()),
            (Tone::Warning, palette.warning()),
            (Tone::Accent, palette.pane_accent()),
        ];
        for (tone, expected) in cases {
            assert_eq!(tone.color(&palette), expected, "{tone:?}");
        }
    }

    #[test]
    fn tone_names_are_the_wit_names() {
        let names = [
            ("neutral", Tone::Neutral),
            ("muted", Tone::Muted),
            ("positive", Tone::Positive),
            ("negative", Tone::Negative),
            ("warning", Tone::Warning),
            ("accent", Tone::Accent),
        ];
        for (name, tone) in names {
            let parsed = serde_json::from_str::<Tone>(&format!("\"{name}\""));
            assert_eq!(parsed.ok(), Some(tone), "{name}");
        }
    }

    #[test]
    fn an_unknown_tone_is_rejected() {
        assert!(
            serde_json::from_str::<Tone>("\"loud\"").is_err(),
            "unknown tone must not parse"
        );
    }
}
