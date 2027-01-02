use serde::Deserialize;

use crate::model::live::Entities;

const IMAGE_PREFIX: &str = "image:";

use crate::model::live::held::entities::records::folder::folder_state::FolderState;
use crate::model::live::held::entities::records::folder::folder_style::FolderStyle;
use crate::model::live::held::entities::records::folder::write_deny::WriteDeny;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct FolderRecord {
    pub(crate) id: String,
    pub(crate) space_id: String,
    pub(crate) parent_id: String,
    pub(crate) parent_thread_id: String,
    pub(crate) order: i64,
    pub(crate) owner: String,
    pub(crate) owner_key: String,
    pub(crate) path: String,
    pub(crate) style: FolderStyle,
    pub(crate) state: FolderState,
    pub(crate) for_thread: String,
    pub(crate) detached: bool,
    pub(crate) rev: u64,
    pub(crate) write_deny: WriteDeny,
}

impl FolderRecord {
    pub(crate) fn row_parent(
        &self,
        store: &Entities,
    ) -> &str {
        if store.threads.get(&self.parent_thread_id).is_some() {
            return &self.parent_thread_id;
        }
        &self.parent_id
    }

    pub(crate) fn own_thread(&self) -> Option<&str> {
        let owns = !self.detached && !self.for_thread.is_empty();
        owns.then_some(self.for_thread.as_str())
    }

    pub(crate) fn image_url(&self) -> Option<String> {
        let sha = self.style.icon.strip_prefix(IMAGE_PREFIX)?;
        Some(format!(
            "/v1/spaces/{}/folders/{}/icon?v={sha}",
            self.space_id, self.id
        ))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn record(
        space: &str,
        icon: &str,
    ) -> FolderRecord {
        let style = serde_json::json!({"icon": icon});
        serde_json::from_value(serde_json::json!({"id": "f", "spaceId": space, "style": style}))
            .unwrap()
    }

    #[test]
    fn a_folder_is_a_threads_own_until_it_is_detached() {
        let cases = [
            (r#"{"forThread":"t"}"#, Some("t")),
            (r#"{"forThread":"t","detached":true}"#, None),
            ("{}", None),
        ];
        for (data, expected) in cases {
            let record: FolderRecord = serde_json::from_str(data).unwrap();
            assert_eq!(record.own_thread(), expected, "{data}");
        }
    }

    #[test]
    fn the_parent_thread_is_read_and_is_empty_from_a_daemon_that_sends_none() {
        let cases = [
            (r#"{"id":"f","parentId":"r","parentThreadId":"t"}"#, "t"),
            (r#"{"id":"f","parentId":"r"}"#, ""),
        ];
        for (data, expected) in cases {
            let record: FolderRecord = serde_json::from_str(data).unwrap();
            assert_eq!(record.parent_thread_id, expected, "{data}");
            assert_eq!(record.parent_id, "r", "{data}");
        }
    }

    #[test]
    fn only_an_image_icon_has_a_url_and_it_changes_with_the_sha() {
        let cases = [
            ("image:ab12", Some("/v1/spaces/s/folders/f/icon?v=ab12")),
            ("image:cd34", Some("/v1/spaces/s/folders/f/icon?v=cd34")),
            ("git-branch", None),
            ("", None),
        ];
        for (icon, expected) in cases {
            assert_eq!(record("s", icon).image_url().as_deref(), expected, "{icon}");
        }
    }
}
