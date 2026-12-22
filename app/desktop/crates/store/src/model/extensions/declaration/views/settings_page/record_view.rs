use serde::Deserialize;

use crate::extensions::declaration::permissions::add_view::AddView;
use crate::extensions::declaration::views::placement::tool_view::ToolView;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub(crate) struct RecordView {
    pub id: String,
    pub desired: Desired,
    pub state: RunState,
    #[serde(default)]
    pub reason: String,
    #[serde(default)]
    pub version: String,
    #[serde(default)]
    pub digest: String,
    #[serde(default)]
    pub staged_version: String,
    #[serde(default)]
    pub author: String,
    #[serde(default)]
    pub adds: Vec<AddView>,
    #[serde(default)]
    pub tools: Vec<ToolView>,
    #[serde(default)]
    pub needs_keychain: bool,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_record_decodes_with_its_optional_fields_missing() {
        let bare: RecordView =
            serde_json::from_str(r#"{"id":"git","desired":"enabled","state":"running"}"#).unwrap();
        let staged: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0","stagedVersion":"0.9.1","reason":"x"}"#,
        )
        .unwrap();
        assert_eq!(
            (bare.reason.as_str(), bare.staged_version.as_str()),
            ("", "")
        );
        assert_eq!(
            (staged.staged_version.as_str(), staged.reason.as_str()),
            ("0.9.1", "x")
        );
        assert_eq!((bare.adds.len(), bare.tools.len()), (0, 0));
    }

    #[test]
    fn a_record_carries_what_the_manifest_adds_and_its_tools() {
        let listed: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"disabled","state":"off","adds":[{"kind":"ide-tab","title":"Workflows"}],"tools":[{"name":"run","description":"Run one"},{"name":"stop"}]}"#,
        )
        .unwrap();
        let adds: Vec<(&str, &str)> = listed
            .adds
            .iter()
            .map(|add| (add.kind.as_str(), add.title.as_str()))
            .collect();
        assert_eq!(adds, [("ide-tab", "Workflows")]);
        let tools: Vec<(&str, &str)> = listed
            .tools
            .iter()
            .map(|tool| (tool.name.as_str(), tool.description.as_str()))
            .collect();
        assert_eq!(tools, [("run", "Run one"), ("stop", "")]);
    }
}
