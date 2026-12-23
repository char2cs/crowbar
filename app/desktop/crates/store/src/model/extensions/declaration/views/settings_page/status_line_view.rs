use serde::Deserialize;
use settings::Tone;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct StatusLineView {
    #[serde(default)]
    pub tone: String,
    pub text: String,
}

impl StatusLineView {
    pub(crate) fn tone(&self) -> Tone {
        match self.tone.as_str() {
            "positive" => Tone::Success,
            "warning" => Tone::Warning,
            "negative" => Tone::Error,
            _ => Tone::Neutral,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_line_takes_the_tone_the_daemon_names_and_none_for_the_quiet_ones() {
        let cases = [
            ("positive", Tone::Success),
            ("warning", Tone::Warning),
            ("negative", Tone::Error),
            ("neutral", Tone::Neutral),
            ("muted", Tone::Neutral),
            ("accent", Tone::Neutral),
            ("", Tone::Neutral),
        ];
        for (name, tone) in cases {
            let text = format!(r#"{{"tone":"{name}","text":"t"}}"#);
            let line: StatusLineView = serde_json::from_str(&text).unwrap();
            assert_eq!(line.tone(), tone, "{name}");
        }
    }
}
