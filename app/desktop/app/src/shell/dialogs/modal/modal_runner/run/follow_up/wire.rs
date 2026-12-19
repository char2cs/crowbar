use serde::Deserialize;

use crate::shell::dialogs::modal::modal_runner::run::follow_up::param::Param;

#[derive(Deserialize)]
#[serde(tag = "kind", rename_all = "kebab-case")]
pub(super) enum Wire {
    OpenIdeTab {
        tab: String,
        #[serde(default)]
        params: Vec<Param>,
    },
    OpenNewThread {
        parent: String,
        mode: String,
    },
    #[serde(other)]
    Other,
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_kind_the_shell_does_not_know_is_other_and_a_missing_field_is_an_error() {
        let other = serde_json::from_value::<Wire>(json!({"kind": "attach"}));
        assert!(matches!(other, Ok(Wire::Other)));
        let bare = serde_json::from_value::<Wire>(json!({"kind": "open-ide-tab"}));
        assert!(bare.is_err());
    }
}
