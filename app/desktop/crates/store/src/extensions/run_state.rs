use serde::Deserialize;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum RunState {
    Off,
    Idle,
    Running,
    Backoff,
    Crashed,
    NeedsNewerCrowbar,
    QueueFailed,
    #[serde(other)]
    Unknown,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_state_decodes_and_a_future_state_is_unknown() {
        let cases = [
            ("off", RunState::Off),
            ("idle", RunState::Idle),
            ("running", RunState::Running),
            ("backoff", RunState::Backoff),
            ("crashed", RunState::Crashed),
            ("needs-newer-crowbar", RunState::NeedsNewerCrowbar),
            ("queue-failed", RunState::QueueFailed),
            ("sleeping", RunState::Unknown),
        ];
        for (word, expected) in cases {
            let decoded: RunState = serde_json::from_str(&format!("\"{word}\"")).unwrap();
            assert_eq!(decoded, expected, "{word}");
        }
    }
}
