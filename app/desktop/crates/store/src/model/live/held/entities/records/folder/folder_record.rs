use serde::Deserialize;

const IMAGE_PREFIX: &str = "image:";

use crate::model::live::held::entities::records::folder::folder_state::FolderState;
use crate::model::live::held::entities::records::folder::folder_style::FolderStyle;
use crate::model::live::held::entities::records::folder::row_options::RowOptions;
use crate::model::live::held::entities::records::folder::write_deny::WriteDeny;
use crate::model::wire;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct FolderRecord {
    pub(crate) id: String,
    pub(crate) space_id: String,
    pub(crate) parent_id: String,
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
    #[serde(deserialize_with = "wire::field")]
    pub(crate) options: RowOptions,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) working: bool,
}

impl FolderRecord {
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
    use sidebar::{Attention, RowFlow};

    use super::*;

    fn record(
        space: &str,
        icon: &str,
    ) -> FolderRecord {
        let style = serde_json::json!({"icon": icon});
        serde_json::from_value(serde_json::json!({"id": "f", "spaceId": space, "style": style}))
            .unwrap()
    }

    fn decoded(data: serde_json::Value) -> FolderRecord {
        serde_json::from_value(data).unwrap()
    }

    #[test]
    fn a_folder_reads_its_options_and_leaves_out_what_it_cannot() {
        let flow = RowFlow {
            extension: "workflow".into(),
            id: "change-workflow".into(),
        };
        let all = RowOptions {
            newest_first: true,
            folded: true,
            fixed: true,
            attention: Attention::Failed,
            flow: Some(flow),
        };
        let cases = [
            (serde_json::json!({}), RowOptions::default(), false),
            (
                serde_json::json!({"options": null, "working": null}),
                RowOptions::default(),
                false,
            ),
            (
                serde_json::json!({"options": "all", "working": "yes"}),
                RowOptions::default(),
                false,
            ),
            (
                serde_json::json!({"working": true, "options": {"newestFirst": true,
                    "folded": true, "fixed": true, "attention": "failed",
                    "flow": {"ext": "workflow", "id": "change-workflow"}}}),
                all,
                true,
            ),
            (
                serde_json::json!({"options": {"attention": "purple", "folded": true,
                    "flow": {"id": "no-extension"}}}),
                RowOptions {
                    folded: true,
                    ..RowOptions::default()
                },
                false,
            ),
            (
                serde_json::json!({"options": {"attention": "waiting"}}),
                RowOptions {
                    attention: Attention::Waiting,
                    ..RowOptions::default()
                },
                false,
            ),
        ];
        for (data, options, working) in cases {
            let record = decoded(data.clone());
            assert_eq!(
                (record.options, record.working),
                (options, working),
                "{data}"
            );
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
