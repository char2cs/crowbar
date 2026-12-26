use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(any(test, feature = "fake"), derive(serde::Serialize))]
#[serde(default)]
pub struct Problem {
    pub code: String,
    pub message: String,
}
