use serde::Deserialize;
use settings::Line;

use crate::extensions::declaration::views::settings_page::reported::wire_tone::wire_tone;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct StatusLineView {
    #[serde(default)]
    pub tone: String,
    pub text: String,
}

impl StatusLineView {
    pub(crate) fn line(&self) -> Line {
        Line::plain(self.text.as_str()).toned(wire_tone(&self.tone))
    }
}

#[cfg(test)]
mod tests {
    use settings::Tone;

    use super::*;

    #[test]
    fn a_line_says_its_text_in_its_tone() {
        let line: StatusLineView =
            serde_json::from_str(r#"{"tone":"warning","text":"Not signed in"}"#).unwrap();
        let bare: StatusLineView = serde_json::from_str(r#"{"text":"2 repositories"}"#).unwrap();
        assert_eq!(
            [line.line(), bare.line()],
            [
                Line::plain("Not signed in").toned(Tone::Warning),
                Line::plain("2 repositories"),
            ]
        );
    }
}
