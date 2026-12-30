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
    #[cfg_attr(test, serde(skip_serializing))]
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
    use sidebar::{Anchoring, Attention, Expansion, RowFlow};

    use super::*;
    use crate::model::live::ChildOrder;

    fn record(
        space: &str,
        icon: &str,
    ) -> FolderRecord {
        let style = serde_json::json!({"icon": icon});
        serde_json::from_value(serde_json::json!({"id": "f", "spaceId": space, "style": style}))
            .unwrap()
    }

    type Read = (&'static str, RowOptions, bool);

    const EVERY_OPTION: &str = concat!(
        r#"{"working":true,"options":{"newestFirst":true,"folded":true,"fixed":true,"#,
        r#""attention":"failed","flow":{"ext":"workflow","id":"change-workflow"}}}"#,
    );

    fn every_option() -> RowOptions {
        RowOptions {
            children: ChildOrder::ChatsFirst,
            starts: Expansion::Collapsed,
            anchoring: Anchoring::Anchored,
            attention: Attention::Failed,
            flow: Some(change_flow()),
        }
    }

    fn change_flow() -> RowFlow {
        RowFlow {
            extension: "workflow".into(),
            id: "change-workflow".into(),
        }
    }

    fn waiting() -> RowOptions {
        RowOptions {
            attention: Attention::Waiting,
            ..RowOptions::default()
        }
    }

    fn folded() -> RowOptions {
        RowOptions {
            starts: Expansion::Collapsed,
            ..RowOptions::default()
        }
    }

    fn assert_read(cases: &[Read]) {
        for (data, options, working) in cases {
            let record: FolderRecord = serde_json::from_str(data).unwrap();
            assert_eq!(
                (&record.options, record.working),
                (options, *working),
                "{data}"
            );
        }
    }

    #[test]
    fn a_folder_reads_its_options_and_one_without_any_has_none() {
        assert_read(&[
            ("{}", RowOptions::default(), false),
            (EVERY_OPTION, every_option(), true),
            (r#"{"options":{"attention":"waiting"}}"#, waiting(), false),
        ]);
    }

    #[test]
    fn an_option_that_cannot_be_read_is_left_out_and_the_others_stay() {
        assert_read(&[
            (
                r#"{"options":null,"working":null}"#,
                RowOptions::default(),
                false,
            ),
            (
                r#"{"options":"all","working":"yes"}"#,
                RowOptions::default(),
                false,
            ),
            (
                r#"{"options":{"attention":"purple","folded":true,"flow":{"id":"no-extension"}}}"#,
                folded(),
                false,
            ),
        ]);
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
