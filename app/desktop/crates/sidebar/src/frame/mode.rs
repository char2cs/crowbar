use serde::{Deserialize, Serialize};

use crate::frame::extension_panel::ExtensionPanel;
use crate::shell::Focus;
use crate::shell::PanelEntry;

#[derive(Debug, Clone, PartialEq, Eq, Hash, Default, Serialize, Deserialize)]
pub enum Mode {
    Files,
    Extension(ExtensionPanel),
    #[default]
    #[serde(other)]
    Chats,
}

impl Mode {
    pub fn is_available(
        &self,
        (focus, panels): (Focus, &[PanelEntry]),
    ) -> bool {
        match self {
            Self::Chats => true,
            Self::Files => focus != Focus::Nothing,
            Self::Extension(panel) => panels.iter().any(|entry| &entry.panel == panel),
        }
    }

    #[must_use]
    pub fn shown(
        &self,
        (focus, panels): (Focus, &[PanelEntry]),
    ) -> Self {
        if self.is_available((focus, panels)) {
            return self.clone();
        }
        Self::Chats
    }

    pub fn listed(panels: &[PanelEntry]) -> Vec<Self> {
        let extensions = panels
            .iter()
            .map(|entry| Self::Extension(entry.panel.clone()));
        [Self::Chats, Self::Files]
            .into_iter()
            .chain(extensions)
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn entry(
        extension: &str,
        panel: &str,
    ) -> PanelEntry {
        PanelEntry::new(
            ExtensionPanel::new(extension, panel),
            "Changes",
            "git-branch",
            "ui/changes.html",
        )
    }

    fn changes() -> Mode {
        Mode::Extension(ExtensionPanel::new("git", "changes"))
    }

    #[test]
    fn availability_follows_the_focus_and_the_enabled_panels() {
        let listed = [entry("git", "changes")];
        let cases = [
            (Mode::Chats, Focus::Nothing, true),
            (Mode::Files, Focus::Nothing, false),
            (Mode::Files, Focus::Workspace, true),
            (changes(), Focus::Nothing, true),
            (changes(), Focus::Repository, true),
        ];
        for (mode, focus, expected) in cases {
            assert_eq!(
                mode.is_available((focus, &listed)),
                expected,
                "{mode:?} with {focus:?}"
            );
        }
        assert!(
            !changes().is_available((Focus::Repository, &[])),
            "extension off"
        );
    }

    #[test]
    fn a_panel_that_went_away_falls_back_to_chats_without_being_forgotten() {
        let chosen = changes();
        assert_eq!(chosen.shown((Focus::Repository, &[])), Mode::Chats, "off");
        assert_eq!(
            chosen.shown((Focus::Repository, &[entry("git", "changes")])),
            chosen,
            "back when enabled"
        );
    }

    #[test]
    fn the_list_is_chats_and_files_then_each_panel_in_extension_order() {
        let panels = [entry("git", "changes"), entry("other", "board")];
        assert_eq!(
            Mode::listed(&panels),
            [
                Mode::Chats,
                Mode::Files,
                changes(),
                Mode::Extension(ExtensionPanel::new("other", "board")),
            ]
        );
        assert_eq!(Mode::listed(&[]), [Mode::Chats, Mode::Files]);
    }

    #[test]
    fn a_saved_changes_choice_from_before_loads_as_chats() {
        let loaded: Mode = serde_json::from_str("\"Changes\"").unwrap();
        assert_eq!(loaded, Mode::Chats);
        let saved = serde_json::to_string(&changes()).unwrap();
        assert_eq!(serde_json::from_str::<Mode>(&saved).unwrap(), changes());
    }
}
