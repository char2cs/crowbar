use serde::Deserialize;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(from = "String")]
#[cfg_attr(test, serde(rename_all = "lowercase"))]
pub(crate) enum OperationState {
    Accepted,
    Running,
    Succeeded,
    Failed,
    Lapsed,
    Cancelled,
    #[default]
    Unknown,
}

impl From<String> for OperationState {
    fn from(said: String) -> Self {
        match said.as_str() {
            "accepted" => Self::Accepted,
            "running" => Self::Running,
            "succeeded" => Self::Succeeded,
            "failed" => Self::Failed,
            "lapsed" => Self::Lapsed,
            "cancelled" => Self::Cancelled,
            _ => Self::Unknown,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_state_the_daemon_says_is_read_and_another_is_unknown() {
        let cases = [
            ("accepted", OperationState::Accepted),
            ("running", OperationState::Running),
            ("succeeded", OperationState::Succeeded),
            ("failed", OperationState::Failed),
            ("lapsed", OperationState::Lapsed),
            ("cancelled", OperationState::Cancelled),
            ("", OperationState::Unknown),
        ];
        for (said, state) in cases {
            assert_eq!(OperationState::from(said.to_owned()), state, "{said}");
        }
    }
}
