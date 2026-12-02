use serde::{Deserialize, Serialize};

use crate::control::config::key_chord::KeyChord;
use crate::identity::CommandId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct KeyBinding {
    keys: KeyChord,
    command: CommandId,
}

impl KeyBinding {
    #[must_use]
    pub fn new(
        keys: KeyChord,
        command: CommandId,
    ) -> Self {
        Self { keys, command }
    }

    #[must_use]
    pub fn keys(&self) -> &KeyChord {
        &self.keys
    }

    #[must_use]
    pub fn command(&self) -> &CommandId {
        &self.command
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn round_trips_and_validates_both_parts() {
        let binding = KeyBinding::new(
            KeyChord::new("mod+k").unwrap(),
            CommandId::new("core.palette").unwrap(),
        );
        let text = serde_json::to_string(&binding).unwrap();
        assert_eq!(
            text, r#"{"keys":"mod+k","command":"core.palette"}"#,
            "wire shape"
        );
        assert_eq!(
            serde_json::from_str::<KeyBinding>(&text).unwrap(),
            binding,
            "round trip"
        );
        assert!(
            serde_json::from_str::<KeyBinding>(r#"{"keys":"mod k","command":"x"}"#).is_err(),
            "bad chord"
        );
        assert!(
            serde_json::from_str::<KeyBinding>(r#"{"keys":"k","command":"a b"}"#).is_err(),
            "bad command"
        );
    }
}
