use serde::Deserialize;

use crate::extensions::declaration::permissions::grant_state::GrantState;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct GrantView {
    pub extension: String,
    pub capability: String,
    pub state: GrantState,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_grant_decodes_and_what_only_the_engine_reads_is_left_alone() {
        let grant: GrantView = serde_json::from_str(
            r#"{"extension":"git","capability":"process:git","state":"approved","basis":"install","decidedAt":"2026-12-01T10:00:00Z"}"#,
        )
        .unwrap();
        assert_eq!(
            (grant.extension.as_str(), grant.capability.as_str()),
            ("git", "process:git")
        );
        assert_eq!(grant.state, GrantState::Approved);
    }
}
