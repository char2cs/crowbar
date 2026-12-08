use serde::Serialize;
use settingsview::ShownRow;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct SettingRow {
    key: String,
    label: String,
    value: String,
}

impl SettingRow {
    pub(crate) fn listed(rows: Vec<ShownRow>) -> Vec<Self> {
        rows.into_iter()
            .map(|row| Self {
                key: row.key,
                label: row.label,
                value: row.value,
            })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn shown(
        key: &str,
        label: &str,
        value: &str,
    ) -> ShownRow {
        ShownRow {
            key: key.to_owned(),
            label: label.to_owned(),
            value: value.to_owned(),
        }
    }

    #[test]
    fn rows_keep_their_order_and_serialise_as_key_and_value() {
        let rows = SettingRow::listed(vec![
            shown("font.size", "Font size", "15"),
            shown("theme", "Theme", ""),
        ]);
        assert_eq!(
            serde_json::to_string(&rows).unwrap(),
            r#"[{"key":"font.size","label":"Font size","value":"15"},{"key":"theme","label":"Theme","value":""}]"#
        );
    }
}
