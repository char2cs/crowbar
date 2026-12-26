use serde::Deserialize;
use serde_json::Value;

use crate::extensions::runtime::follow::change_feed::change::Change;

const SIGNAL: &str = "signal";
const CHANGED: &str = "extension.changed";

#[derive(Deserialize)]
pub(crate) struct Announcement {
    t: String,
    #[serde(default)]
    kind: String,
    #[serde(default)]
    id: String,
    #[serde(default)]
    data: Option<Value>,
}

impl Announcement {
    pub(crate) fn change(text: &str) -> Option<Change> {
        let announcement: Self = serde_json::from_str(text).ok()?;
        if announcement.t != SIGNAL || announcement.kind != CHANGED {
            return None;
        }
        announcement.extension().map(|id| Change { id })
    }

    fn extension(self) -> Option<String> {
        let named = self
            .data
            .as_ref()
            .and_then(|data| data.get("id"))
            .and_then(Value::as_str)
            .map(str::to_owned);
        named.or(Some(self.id)).filter(|id| !id.is_empty())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_an_extension_change_naming_its_extension_is_a_change() {
        let signal = |kind: &str, id: &str, data: &str| {
            format!(
                r#"{{"t":"signal","scope":"spaces","kind":"{kind}","id":"{id}","data":{data}}}"#
            )
        };
        let announced = r#"{"id":"git","state":"installed","version":"1.0.0"}"#;
        let cases = [
            (signal(CHANGED, "", announced), Some("git")),
            (signal(CHANGED, "dw", announced), Some("git")),
            (signal(CHANGED, "dw", r#"{"state":"removed"}"#), Some("dw")),
            (signal(CHANGED, "dw", "null"), Some("dw")),
            (signal(CHANGED, "", r#"{"state":"removed"}"#), None),
            (signal("decorations.changed", "dw", announced), None),
            (
                r#"{"t":"signal","scope":"spaces","kind":"extension.changed"}"#.to_owned(),
                None,
            ),
            (r#"{"t":"ready","epoch":"e"}"#.to_owned(), None),
            ("not a frame".to_owned(), None),
        ];
        for (text, expected) in cases {
            let heard = Announcement::change(&text).map(|change| change.id);
            assert_eq!(heard.as_deref(), expected, "{text}");
        }
    }
}
