use serde::Deserialize;

use crate::slots::views::entry_view::EntryView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct SnapshotView {
    pub revision: u64,
    #[serde(default)]
    pub entries: Vec<EntryView>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_snapshot_decodes_from_the_wire() {
        let snapshot: SnapshotView = serde_json::from_str(
            r#"{"revision":7,"entries":[{"owner":"git","space":"s1","targetKind":"file","targetId":"a.go","surface":"row.badges","items":[{"kind":"badge","data":{"text":"M"}}]}]}"#,
        )
        .unwrap();
        assert_eq!(snapshot.revision, 7);
        assert_eq!(snapshot.entries[0].target_id, "a.go");
        assert_eq!(snapshot.entries[0].items[0].kind, "badge");
    }
}
