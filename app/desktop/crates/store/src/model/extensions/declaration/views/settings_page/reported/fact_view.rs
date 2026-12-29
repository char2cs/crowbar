use serde::Deserialize;
use settings::{Fact, Line};

use crate::extensions::declaration::views::settings_page::reported::wire_tone::wire_tone;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct FactView {
    pub label: String,
    #[serde(default)]
    pub value: String,
    #[serde(default)]
    pub tone: String,
    #[serde(default)]
    pub note: Option<String>,
}

impl FactView {
    pub(crate) fn fact(&self) -> Fact {
        let value = Line::plain(self.value.as_str()).toned(wire_tone(&self.tone));
        let note = self.note.as_deref().filter(|note| !note.is_empty());
        note.map(Line::plain)
            .into_iter()
            .fold(Fact::new(self.label.as_str(), value), Fact::note)
    }
}

#[cfg(test)]
mod tests {
    use settings::Tone;

    use super::*;

    #[test]
    fn a_fact_keeps_its_tone_and_only_a_written_note() {
        let cases = [
            (
                r#"{"label":"Tool","value":"Not installed","tone":"warning","note":"Optional."}"#,
                Fact::new("Tool", Line::plain("Not installed").toned(Tone::Warning))
                    .note(Line::plain("Optional.")),
            ),
            (
                r#"{"label":"Tool","value":"2.54.0","tone":"neutral","note":""}"#,
                Fact::new("Tool", Line::plain("2.54.0")),
            ),
            (r#"{"label":"Tool"}"#, Fact::new("Tool", Line::plain(""))),
        ];
        for (json, expected) in cases {
            let view: FactView = serde_json::from_str(json).unwrap();
            assert_eq!(view.fact(), expected, "{json}");
        }
    }
}
