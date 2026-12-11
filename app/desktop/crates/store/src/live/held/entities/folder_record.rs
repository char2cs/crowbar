use serde::Deserialize;

use crate::live::held::entities::folder_state::FolderState;
use crate::live::held::entities::folder_style::FolderStyle;
use crate::live::held::entities::write_deny::WriteDeny;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct FolderRecord {
    pub(crate) id: String,
    pub(crate) space_id: String,
    pub(crate) project_id: String,
    pub(crate) repo_id: String,
    pub(crate) parent_id: String,
    pub(crate) name: String,
    pub(crate) order: i64,
    pub(crate) created_at: String,
    pub(crate) owner: String,
    pub(crate) owner_key: String,
    pub(crate) path: String,
    pub(crate) style: FolderStyle,
    pub(crate) state: FolderState,
    pub(crate) for_thread: String,
    pub(crate) detached: bool,
    pub(crate) rev: u64,
    pub(crate) enabled: bool,
    pub(crate) write_deny: WriteDeny,
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn the_owner_flag_is_held_as_the_engine_sent_it() {
        let cases = [
            (json!({"id": "f", "enabled": false}), false),
            (json!({"id": "f", "enabled": true}), true),
            (json!({"id": "f"}), false),
        ];
        for (data, expected) in cases {
            let folder: FolderRecord = serde_json::from_value(data).unwrap();
            assert_eq!(folder.enabled, expected);
        }
    }
}
