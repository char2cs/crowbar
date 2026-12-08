use serde::Serialize;
use serde_json::Value;

use crate::automation::snapshot::Snapshot;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(tag = "status")]
pub(crate) enum Outcome {
    #[serde(rename = "ok")]
    Done,
    #[serde(rename = "elements")]
    Elements { elements: Vec<Value> },
    #[serde(rename = "value")]
    Value { value: String },
    #[serde(rename = "snapshot")]
    Snapshot(Box<Snapshot>),
    #[serde(rename = "screenshot")]
    Screenshot { png_base64: String },
    #[serde(rename = "error")]
    Failed { message: String },
}

impl Outcome {
    pub(crate) fn failed(message: impl std::fmt::Display) -> Self {
        Self::Failed {
            message: message.to_string(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_failure_carries_the_text_of_its_cause() {
        assert_eq!(
            Outcome::failed(42),
            Outcome::Failed {
                message: "42".into()
            }
        );
    }
}
