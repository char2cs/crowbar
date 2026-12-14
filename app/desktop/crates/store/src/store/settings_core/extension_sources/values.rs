pub(super) fn held_value(json: &serde_json::Value) -> Option<settings::Value> {
    match json {
        serde_json::Value::Bool(flag) => Some(settings::Value::Bool(*flag)),
        serde_json::Value::Number(number) => number.as_f64().map(settings::Value::Number),
        serde_json::Value::String(text) => Some(settings::Value::Text(text.clone())),
        _ => None,
    }
}

pub(super) fn json_value(value: &settings::Value) -> Option<serde_json::Value> {
    match value {
        settings::Value::Bool(flag) => Some(serde_json::Value::Bool(*flag)),
        settings::Value::Number(number) => serde_json::Number::from_f64(*number).map(Into::into),
        settings::Value::Text(text) => Some(serde_json::Value::String(text.clone())),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const FRACTION: f64 = 2.5;

    #[test]
    fn setting_values_cross_between_the_registry_and_the_rows() {
        let cases = [
            (serde_json::json!(true), settings::Value::Bool(true)),
            (
                serde_json::json!(FRACTION),
                settings::Value::Number(FRACTION),
            ),
            (
                serde_json::json!("x"),
                settings::Value::Text("x".to_owned()),
            ),
        ];
        for (json, held) in cases {
            assert_eq!(held_value(&json), Some(held.clone()));
            assert_eq!(json_value(&held), Some(json));
        }
        assert_eq!(held_value(&serde_json::json!({})), None);
    }
}
