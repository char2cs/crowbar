use serde::Deserialize;
use serde_json::Value;

fn enabled_by_default() -> bool {
    true
}

#[derive(Clone, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "camelCase")]
pub struct ActionState {
    pub id: String,
    #[serde(default = "enabled_by_default")]
    pub enabled: bool,
    #[serde(default)]
    pub checked: Option<bool>,
    #[serde(default)]
    pub label: String,
    #[serde(default)]
    pub tooltip: Option<String>,
    #[serde(default)]
    pub params: Vec<(String, String)>,
}

impl ActionState {
    pub fn read_all(json: &str) -> Result<Vec<Self>, serde_json::Error> {
        let entries: Vec<Value> = serde_json::from_str(json)?;
        Ok(entries
            .into_iter()
            .filter_map(|entry| serde_json::from_value(entry).ok())
            .collect())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_state_defaults_to_enabled_and_malformed_ones_are_skipped() {
        let json = r#"[{"id":"a"},{"id":"b","enabled":false,"checked":true},{"x":1}]"#;
        let states = ActionState::read_all(json).unwrap_or_default();
        let facts: Vec<_> = states
            .iter()
            .map(|state| (state.id.as_str(), state.enabled, state.checked))
            .collect();
        assert_eq!(facts, [("a", true, None), ("b", false, Some(true))]);
        assert!(ActionState::read_all("{}").is_err(), "not a list");
    }
}
