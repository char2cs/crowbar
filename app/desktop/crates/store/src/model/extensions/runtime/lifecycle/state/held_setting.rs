use serde_json::Value;

use crate::extensions::declaration::views::settings_page::setting_view::SettingView;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct HeldSetting {
    pub value: Value,
    pub reset: bool,
}

impl HeldSetting {
    pub(crate) fn chosen(value: Value) -> Self {
        Self {
            value,
            reset: false,
        }
    }

    pub(crate) fn of(view: &SettingView) -> Self {
        Self {
            value: view.decoded(),
            reset: view.reset,
        }
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_read_value_keeps_its_reset_mark_and_a_chosen_one_has_none() {
        let view: SettingView =
            serde_json::from_str(r#"{"key":"a","value":"false","reset":true}"#).unwrap();
        let read = HeldSetting::of(&view);
        assert_eq!((read.value, read.reset), (json!(false), true));
        assert!(!HeldSetting::chosen(json!(true)).reset);
    }
}
