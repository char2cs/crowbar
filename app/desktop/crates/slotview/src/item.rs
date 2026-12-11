use serde::Deserialize;
use serde_json::Value;

use crate::{Badge, Segment};

#[derive(Clone, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "kebab-case")]
pub enum Item {
    Subtitle {
        segments: Vec<Segment>,
        priority: i32,
    },
    Badge(Badge),
}

impl Item {
    pub fn read_all(json: &str) -> Result<Vec<Self>, serde_json::Error> {
        let entries: Vec<Value> = serde_json::from_str(json)?;
        Ok(entries
            .into_iter()
            .filter_map(|entry| serde_json::from_value(entry).ok())
            .collect())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::Tone;

    fn subtitle(priority: i32) -> Item {
        let segment = Segment {
            text: "main".to_owned(),
            tone: Tone::Muted,
            mono: true,
        };
        Item::Subtitle {
            segments: vec![segment],
            priority,
        }
    }

    fn badge(text: &str) -> Item {
        Item::Badge(Badge {
            icon: None,
            text: Some(text.to_owned()),
            tone: Tone::Positive,
            tooltip: None,
            lead: false,
            compact: true,
        })
    }

    #[test]
    fn items_are_read_in_order_and_unknown_ones_skipped() {
        let known_subtitle = r#"{"subtitle":{"segments":[{"text":"main","tone":"muted","mono":true}],"priority":2}}"#;
        let known_badge = r#"{"badge":{"text":"A","tone":"positive","lead":false,"compact":true}}"#;
        let unknown_case = r#"{"hologram":{"depth":3}}"#;
        let unknown_tone = r#"{"badge":{"tone":"loud","lead":false,"compact":false}}"#;
        let cases = [
            (
                "known",
                format!("[{known_subtitle},{known_badge}]"),
                vec![subtitle(2), badge("A")],
            ),
            (
                "unknown skipped",
                format!("[{unknown_case},{unknown_tone},{known_badge}]"),
                vec![badge("A")],
            ),
            ("empty", "[]".to_owned(), vec![]),
        ];
        for (name, json, expected) in cases {
            assert_eq!(Item::read_all(&json).ok(), Some(expected), "{name}");
        }
    }

    #[test]
    fn a_frame_that_is_not_a_list_is_an_error() {
        assert!(Item::read_all("{}").is_err(), "not a list");
    }
}
