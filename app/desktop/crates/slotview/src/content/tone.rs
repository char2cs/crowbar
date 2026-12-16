use serde::Deserialize;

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

#[cfg(test)]
mod tests {
    use super::*;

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
