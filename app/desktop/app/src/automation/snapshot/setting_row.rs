use serde::Serialize;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct SettingRow {
    key: String,
    value: String,
}

impl SettingRow {
    pub(crate) fn listed(rows: Vec<(String, String)>) -> Vec<Self> {
        rows.into_iter()
            .map(|(key, value)| Self { key, value })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rows_keep_their_order_and_serialise_as_key_and_value() {
        let rows = SettingRow::listed(vec![
            ("font.size".to_owned(), "15".to_owned()),
            ("theme".to_owned(), String::new()),
        ]);
        assert_eq!(
            serde_json::to_string(&rows).unwrap(),
            r#"[{"key":"font.size","value":"15"},{"key":"theme","value":""}]"#
        );
    }
}
