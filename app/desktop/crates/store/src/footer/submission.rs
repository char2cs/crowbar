use std::collections::BTreeMap;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Submission {
    pub extension: String,
    pub submit: String,
    pub values: BTreeMap<String, String>,
}
