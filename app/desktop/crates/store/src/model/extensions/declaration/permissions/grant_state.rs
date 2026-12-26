use serde::Deserialize;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum GrantState {
    Approved,
    NeedsApproval,
    Revoked,
    #[serde(other)]
    Unknown,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_grant_state_decodes_and_a_future_one_is_unknown() {
        let cases = [
            ("approved", GrantState::Approved),
            ("needs-approval", GrantState::NeedsApproval),
            ("revoked", GrantState::Revoked),
            ("expired", GrantState::Unknown),
        ];
        for (word, expected) in cases {
            let decoded: GrantState = serde_json::from_str(&format!("\"{word}\"")).unwrap();
            assert_eq!(decoded, expected, "{word}");
        }
    }
}
