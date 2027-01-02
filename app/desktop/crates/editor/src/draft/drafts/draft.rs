use serde::{Deserialize, Serialize};

use crate::draft::drafts::sent_texts::SentTexts;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Draft {
    pub uri: String,
    pub text: String,
    pub saved_text: String,
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub detached: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub version: Option<String>,
    #[serde(default, skip_serializing_if = "SentTexts::is_empty")]
    pub sent: SentTexts,
}

impl Draft {
    #[must_use]
    pub fn unsaved(
        &self,
        disk: Option<&str>,
    ) -> bool {
        let on_disk = disk.unwrap_or(&self.saved_text);
        self.text != self.saved_text && self.text != on_disk
    }

    #[must_use]
    pub fn over(
        self,
        (disk, version): (&str, Option<&str>),
    ) -> Self {
        if !self.sent.holds(disk) {
            return self;
        }
        Self {
            saved_text: disk.to_owned(),
            version: version.map(str::to_owned),
            sent: SentTexts::default(),
            ..self
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn draft(
        text: &str,
        saved_text: &str,
    ) -> Draft {
        Draft {
            uri: "crowbar://host/%2Fa".to_owned(),
            text: text.to_owned(),
            saved_text: saved_text.to_owned(),
            detached: false,
            version: None,
            sent: SentTexts::default(),
        }
    }

    #[test]
    fn a_draft_is_unsaved_only_while_its_text_is_on_neither_side() {
        let cases = [
            (draft("b", "a"), None, true),
            (draft("b", "a"), Some("a"), true),
            (draft("b", "a"), Some("b"), false),
            (draft("a", "a"), Some("c"), false),
        ];
        for (draft, disk, expected) in cases {
            assert_eq!(draft.unsaved(disk), expected, "{draft:?} over {disk:?}");
        }
    }

    #[test]
    fn a_draft_over_a_text_it_sent_itself_starts_from_that_text() {
        let mut typed = draft("c", "a");
        typed.sent.add("b");
        for (disk, saved) in [("b", "b"), ("theirs", "a"), ("a", "a")] {
            let over = typed.clone().over((disk, Some("v2")));
            assert_eq!(over.saved_text, saved, "over {disk}");
            assert_eq!(over.version.is_some(), disk == "b", "over {disk}");
            assert_eq!(over.text, "c", "what was typed is kept");
        }
    }
}
