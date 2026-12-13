pub(super) mod modal_consent;

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::control::payload::ModalConsent;

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ModalResult {
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub value: Option<Value>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub then: Option<Value>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub consent: Option<ModalConsent>,
    #[serde(
        default,
        rename = "resume-consent",
        skip_serializing_if = "Option::is_none"
    )]
    pub resume_consent: Option<ModalConsent>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_result_round_trips_with_only_the_fields_it_sets() {
        let cases = [
            r"{}",
            r#"{"value":{"ok":true}}"#,
            r#"{"consent":"discard-work-at-risk","resume-consent":"keep-work-at-risk"}"#,
            r#"{"value":1,"then":{"kind":"open-thread"}}"#,
        ];
        for text in cases {
            let result: ModalResult = serde_json::from_str(text).unwrap();
            assert_eq!(serde_json::to_string(&result).unwrap(), text);
        }
    }

    #[test]
    fn an_unknown_consent_is_refused() {
        let text = r#"{"consent":"discard-everything"}"#;
        assert!(serde_json::from_str::<ModalResult>(text).is_err());
    }
}
