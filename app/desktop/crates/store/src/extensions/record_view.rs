use serde::Deserialize;

use crate::extensions::desired::Desired;
use crate::extensions::run_state::RunState;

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
    }
}
