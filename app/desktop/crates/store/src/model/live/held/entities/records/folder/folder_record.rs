use serde::Deserialize;

const IMAGE_PREFIX: &str = "image:";

use crate::model::live::held::entities::records::folder::folder_options::FolderOptions;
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
    pub(crate) options: FolderOptions,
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
    use super::*;
    use crate::model::live::held::entities::records::folder::folder_options::folder_flow::FolderFlow;
    use crate::model::live::held::entities::records::folder::folder_options::folder_order::FolderOrder;

    fn record(
        space: &str,
        icon: &str,
    ) -> FolderRecord {
        let style = serde_json::json!({"icon": icon});
        serde_json::from_value(serde_json::json!({"id": "f", "spaceId": space, "style": style}))
            .unwrap()
    }

    #[test]
    fn a_frame_carries_the_rows_options_and_work_and_leaving_them_out_means_no() {
        let frame = serde_json::json!({
            "id": "f",
            "options": {"newestFirst": true, "folded": true, "fixed": true,
                "attention": "waiting", "flow": {"ext": "flow", "id": "change"}},
            "working": true,
        });
        let set: FolderRecord = serde_json::from_value(frame).unwrap();
        let flow = FolderFlow {
            ext: "flow".into(),
            id: "change".into(),
        };
        let wanted = FolderOptions {
            order: FolderOrder {
                newest_first: true,
                fixed: true,
            },
            folded: true,
            attention: "waiting".into(),
            flow: Some(flow),
        };
        assert_eq!((set.options, set.working), (wanted, true));

        let plain = record("s", "");
        assert_eq!(
            (plain.options, plain.working),
            (FolderOptions::default(), false)
        );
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
