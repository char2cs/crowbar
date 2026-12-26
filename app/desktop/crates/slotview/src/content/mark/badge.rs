use serde::Deserialize;

use crate::Tone;

#[derive(Clone, Debug, Deserialize, Eq, PartialEq)]
pub struct Badge {
    #[serde(default)]
    pub icon: Option<String>,
    #[serde(default)]
    pub text: Option<String>,
    pub tone: Tone,
    #[serde(default)]
    pub tooltip: Option<String>,
    pub lead: bool,
    pub compact: bool,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_badge_reads_from_slots_json() {
        let bare = Badge {
            icon: None,
            text: None,
            tone: Tone::Muted,
            tooltip: None,
            lead: false,
            compact: false,
        };
        let full = Badge {
            icon: Some("lock".to_owned()),
            text: Some("M".to_owned()),
            tone: Tone::Warning,
            tooltip: Some("Modified".to_owned()),
            lead: true,
            compact: true,
        };
        let cases = [
            (
                "bare",
                r#"{"tone":"muted","lead":false,"compact":false}"#,
                Some(bare),
            ),
            (
                "full",
                r#"{"icon":"lock","text":"M","tone":"warning","tooltip":"Modified","lead":true,"compact":true}"#,
                Some(full),
            ),
            ("flags are required", r#"{"tone":"accent"}"#, None),
            (
                "unknown tone",
                r#"{"tone":"loud","lead":false,"compact":false}"#,
                None,
            ),
        ];
        for (name, json, expected) in cases {
            let parsed = serde_json::from_str::<Badge>(json).ok();
            assert_eq!(parsed, expected, "{name}");
        }
    }
}
