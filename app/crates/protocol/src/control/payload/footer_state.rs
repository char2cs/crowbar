pub(super) mod unanswered;

use serde::{Deserialize, Serialize};

use crate::control::payload::Unanswered;
use crate::identity::ExtensionId;

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct FooterState {
    pub waiting: Vec<ExtensionId>,
    pub did_not_answer: Vec<Unanswered>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_state_names_who_is_awaited_and_who_stayed_silent() {
        let cases = [
            r#"{"waiting":[],"didNotAnswer":[]}"#,
            r#"{"waiting":["git"],"didNotAnswer":[{"extensionId":"jira","name":"Jira"}]}"#,
        ];
        for text in cases {
            let state: FooterState = serde_json::from_str(text).unwrap();
            assert_eq!(serde_json::to_string(&state).unwrap(), text);
        }
    }
}
