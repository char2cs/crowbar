use serde::Serialize;
use settingsview::Shown;

use crate::system::automation::report::snapshot::settings::setting_group::SettingGroup;
use crate::system::automation::report::snapshot::settings::setting_row::SettingRow;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct SettingsEntry {
    page: String,
    search: String,
    rows: Vec<SettingRow>,
    cards: Vec<SettingGroup>,
    #[serde(skip_serializing_if = "Option::is_none")]
    dialog: Option<SettingGroup>,
}

impl SettingsEntry {
    pub(crate) fn of(shown: Shown) -> Self {
        Self {
            page: shown.page,
            search: shown.search,
            rows: SettingRow::listed(shown.rows),
            cards: shown.cards.into_iter().map(SettingGroup::of).collect(),
            dialog: shown.dialog.map(SettingGroup::of),
        }
    }
}

#[cfg(test)]
mod tests {
    use settingsview::{ShownGroup, ShownRow};

    use super::*;

    fn font_size() -> ShownRow {
        ShownRow {
            key: "font.size".into(),
            label: "Font size".into(),
            value: "15".into(),
        }
    }

    fn about() -> ShownGroup {
        ShownGroup {
            title: "About".into(),
            rows: Vec::new(),
        }
    }

    #[test]
    fn the_shown_page_serialises_with_its_search_and_rows() {
        let entry = SettingsEntry::of(Shown {
            page: "appearance".into(),
            search: "fo".into(),
            rows: vec![font_size()],
            cards: vec![about()],
            dialog: None,
        });
        assert_eq!(
            serde_json::to_string(&entry).unwrap(),
            r#"{"page":"appearance","search":"fo","rows":[{"key":"font.size","label":"Font size","value":"15"}],"cards":[{"title":"About","rows":[]}]}"#
        );
    }
}
