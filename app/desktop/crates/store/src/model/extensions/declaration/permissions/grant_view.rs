use serde::Deserialize;

use crate::extensions::declaration::permissions::grant_state::GrantState;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct GrantView {
    pub extension: String,
    pub capability: String,
    pub state: GrantState,
    #[serde(default)]
    pub basis: String,
    #[serde(default)]
    pub decided_at: Option<String>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_grant_decodes_with_or_without_a_decision_time() {
        let pending: GrantView = serde_json::from_str(
            r#"{"extension":"dw","capability":"agents:start","state":"needs-approval"}"#,
        )
        .unwrap();
        let decided: GrantView = serde_json::from_str(
            r#"{"extension":"git","capability":"process:git","state":"approved","basis":"install","decidedAt":"2026-12-01T10:00:00Z"}"#,
        )
        .unwrap();
        assert_eq!(pending.decided_at, None);
        assert_eq!(decided.decided_at.as_deref(), Some("2026-12-01T10:00:00Z"));
    }
}
