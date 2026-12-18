use serde::Deserialize;

use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::safe_mode_view::SafeModeView;

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
pub(crate) struct ListView {
    pub extensions: Vec<RecordView>,
    pub safe_mode: SafeModeView,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_list_carries_the_records_and_the_safe_mode() {
        let text = r#"{"extensions":[{"id":"git","desired":"enabled","state":"idle"}],"safeMode":{"active":true,"blamed":["git"]}}"#;
        let view: ListView = serde_json::from_str(text).unwrap();
        assert_eq!(view.extensions.len(), 1);
        assert!(view.safe_mode.active);
        assert_eq!(view.safe_mode.blamed, ["git"]);
    }
}
