pub(crate) mod status_kind;

use serde::{Deserialize, Serialize};

use crate::control::payload::extension::extension_status::status_kind::StatusKind;
use crate::control::payload::text::display_text::DisplayText;
use crate::identity::ExtensionId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ExtensionStatus {
    extension_id: ExtensionId,
    status: StatusKind,
    #[serde(skip_serializing_if = "Option::is_none")]
    reason: Option<DisplayText>,
}

impl ExtensionStatus {
    #[must_use]
    pub fn new(
        extension_id: ExtensionId,
        status: StatusKind,
        reason: Option<DisplayText>,
    ) -> Self {
        Self {
            extension_id,
            status,
            reason,
        }
    }

    #[must_use]
    pub fn extension_id(&self) -> &ExtensionId {
        &self.extension_id
    }

    #[must_use]
    pub fn status(&self) -> StatusKind {
        self.status
    }

    #[must_use]
    pub fn reason(&self) -> Option<&DisplayText> {
        self.reason.as_ref()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn matches_the_host_protocol_shape() {
        let cases = [
            (
                "unavailable with a reason",
                StatusKind::Unavailable,
                Some("crashed"),
                r#"{"extensionId":"git","status":"unavailable","reason":"crashed"}"#,
            ),
            (
                "needs approval with a reason",
                StatusKind::NeedsApproval,
                Some("needs approval"),
                r#"{"extensionId":"git","status":"needsApproval","reason":"needs approval"}"#,
            ),
            (
                "running has no reason",
                StatusKind::Running,
                None,
                r#"{"extensionId":"git","status":"running"}"#,
            ),
        ];
        for (name, kind, reason, expected) in cases {
            let status = ExtensionStatus::new(
                ExtensionId::new("git").unwrap(),
                kind,
                reason.map(|text| DisplayText::new(text).unwrap()),
            );
            let text = serde_json::to_string(&status).unwrap();
            assert_eq!(text, expected, "{name}: shape");
            assert_eq!(
                serde_json::from_str::<ExtensionStatus>(&text).unwrap(),
                status,
                "{name}: round trip"
            );
        }
    }
}
