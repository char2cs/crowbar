use serde::Serialize;
use settingsview::ShownGroup;

use crate::system::automation::report::snapshot::settings::setting_row::SettingRow;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(super) struct SettingGroup {
    title: String,
    rows: Vec<SettingRow>,
}

impl SettingGroup {
    pub(super) fn of(group: ShownGroup) -> Self {
        Self {
            title: group.title,
            rows: SettingRow::listed(group.rows),
        }
    }
}

#[cfg(test)]
mod tests {
    use settingsview::ShownRow;

    use super::*;

    #[test]
    fn a_group_serialises_as_its_title_over_its_rows() {
        let state = ShownRow {
            key: "State".into(),
            label: "State".into(),
            value: "Running".into(),
        };
        let group = SettingGroup::of(ShownGroup {
            title: "Activity".into(),
            rows: vec![state],
        });
        assert_eq!(
            serde_json::to_string(&group).unwrap(),
            r#"{"title":"Activity","rows":[{"key":"State","label":"State","value":"Running"}]}"#
        );
    }
}
