use serde::Deserialize;
use serde_json::Value;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub(crate) struct SettingView {
    pub key: String,
    #[serde(default)]
    pub space: String,
    pub value: String,
    #[serde(default)]
    pub reset: bool,
}

impl SettingView {
    pub(crate) fn slot(&self) -> (String, Option<String>) {
        let space = Some(self.space.clone()).filter(|space| !space.is_empty());
        (self.key.clone(), space)
    }

    pub(crate) fn decoded(&self) -> Value {
        serde_json::from_str(&self.value).unwrap_or_else(|_| Value::String(self.value.clone()))
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_setting_decodes_its_raw_value_and_its_space_slot() {
        let cases = [
            (r#"{"key":"a","value":"true"}"#, ("a", None), json!(true)),
            (
                r#"{"key":"b","space":"s1","value":"fast"}"#,
                ("b", Some("s1")),
                json!("fast"),
            ),
        ];
        for (text, (key, space), value) in cases {
            let view: SettingView = serde_json::from_str(text).unwrap();
            assert_eq!(view.slot(), (key.to_owned(), space.map(str::to_owned)));
            assert_eq!(view.decoded(), value);
        }
    }
}
