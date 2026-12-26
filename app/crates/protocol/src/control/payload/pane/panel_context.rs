use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct PanelContext {
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub thread_id: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub folder_id: Option<DisplayText>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_context_names_only_the_ids_it_has() {
        let cases = [
            r"{}",
            r#"{"threadId":"t1"}"#,
            r#"{"threadId":"t1","folderId":"f1"}"#,
        ];
        for text in cases {
            let context: PanelContext = serde_json::from_str(text).unwrap();
            assert_eq!(serde_json::to_string(&context).unwrap(), text);
        }
    }
}
