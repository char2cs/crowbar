use serde::{Deserialize, Serialize};

use crate::identity::{CommandId, ExtensionId};

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct FlowRef {
    #[serde(rename = "ext")]
    pub extension: ExtensionId,
    pub id: CommandId,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn names_a_flow_with_its_extension() {
        let text = r#"{"ext":"workflow","id":"new-workflow"}"#;
        let flow: FlowRef = serde_json::from_str(text).unwrap();
        assert_eq!(serde_json::to_string(&flow).unwrap(), text);
        for bad in [r#"{"id":"a"}"#, r#"{"ext":"Git","id":"a"}"#, r#""a""#] {
            assert!(serde_json::from_str::<FlowRef>(bad).is_err(), "{bad}");
        }
    }
}
