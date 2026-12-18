use serde::Deserialize;

use crate::slots::slot_sync::changed_entry::ChangedEntry;
use crate::slots::views::key_view::KeyView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct Change {
    pub revision: u64,
    #[serde(default)]
    pub changed: Vec<ChangedEntry>,
    #[serde(default)]
    pub removed: Vec<KeyView>,
}

#[cfg(test)]
mod tests {
    use super::*;

    const REMOVAL: &str = r#"{"revision":3,"removed":[{"owner":"git","space":"s1","target":{"kind":"folder","id":"f"},"surface":"row.subtitle"}]}"#;
    const SET: &str = r#"{"revision":4,"changed":[{"key":{"owner":"git","space":"s1","target":{"kind":"folder","id":"f"},"surface":"row.subtitle"},"items":[],"revision":4}]}"#;

    #[test]
    fn a_change_decodes_with_either_list_missing() {
        let cases = [(REMOVAL, (0, 1)), (SET, (1, 0))];
        for (text, expected) in cases {
            let change: Change = serde_json::from_str(text).unwrap();
            assert_eq!((change.changed.len(), change.removed.len()), expected);
        }
    }
}
