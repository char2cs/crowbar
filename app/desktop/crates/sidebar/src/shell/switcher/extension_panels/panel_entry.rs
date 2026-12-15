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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_panel_entry_keeps_the_panel_and_the_texts_it_was_declared_with() {
        let entry = PanelEntry::new(
            ExtensionPanel::new("git", "changes"),
            "Git",
            "git-branch",
            "git.panel",
        );
        assert_eq!(
            entry,
            PanelEntry {
                panel: ExtensionPanel::new("git", "changes"),
                title: "Git".to_owned(),
                icon: "git-branch".to_owned(),
                entry: "git.panel".to_owned(),
            }
        );
    }
}
