use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub struct ExtensionPanel {
    pub extension: String,
    pub panel: String,
}

impl ExtensionPanel {
    pub fn new(
        extension: impl Into<String>,
        panel: impl Into<String>,
    ) -> Self {
        Self {
            extension: extension.into(),
            panel: panel.into(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_panel_is_named_by_its_extension_and_its_own_id() {
        let panel = ExtensionPanel::new("git", "changes");
        assert_eq!(
            (panel.extension.as_str(), panel.panel.as_str()),
            ("git", "changes")
        );
        assert_ne!(panel, ExtensionPanel::new("other", "changes"));
    }

    #[test]
    fn a_panel_round_trips_through_the_preferences_file() {
        let panel = ExtensionPanel::new("git", "changes");
        let text = serde_json::to_string(&panel).unwrap();
        assert_eq!(
            serde_json::from_str::<ExtensionPanel>(&text).unwrap(),
            panel
        );
    }
}
