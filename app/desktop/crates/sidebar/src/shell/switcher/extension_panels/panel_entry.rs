use crate::frame::ExtensionPanel;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PanelEntry {
    pub panel: ExtensionPanel,
    pub title: String,
    pub icon: String,
    pub entry: String,
}

impl PanelEntry {
    pub fn new(
        panel: ExtensionPanel,
        title: impl Into<String>,
        icon: impl Into<String>,
        entry: impl Into<String>,
    ) -> Self {
        Self {
            panel,
            title: title.into(),
            icon: icon.into(),
            entry: entry.into(),
        }
    }
}
