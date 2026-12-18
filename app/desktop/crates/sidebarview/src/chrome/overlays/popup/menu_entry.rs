use sidebar::Intent;

use crate::chrome::overlays::popup::check::Check;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum MenuEntry {
    Action {
        label: String,
        intent: Intent,
        checked: Option<Check>,
        tooltip: Option<String>,
    },
    Separator,
    Unavailable {
        label: String,
        tooltip: Option<String>,
    },
    Submenu {
        label: String,
        entries: Vec<MenuEntry>,
    },
}

impl MenuEntry {
    pub(crate) fn action(
        label: &str,
        intent: Intent,
    ) -> Self {
        Self::Action {
            label: label.to_owned(),
            intent,
            checked: None,
            tooltip: None,
        }
    }

    pub(crate) fn unavailable(label: &str) -> Self {
        Self::Unavailable {
            label: label.to_owned(),
            tooltip: None,
        }
    }

    #[must_use]
    pub(crate) fn with_tooltip(
        mut self,
        text: String,
    ) -> Self {
        if let Self::Action { tooltip, .. } | Self::Unavailable { tooltip, .. } = &mut self {
            *tooltip = Some(text);
        }
        self
    }

    pub(crate) fn toggle(
        label: &str,
        (check, intent): (Check, Intent),
    ) -> Self {
        Self::Action {
            label: label.to_owned(),
            intent,
            checked: Some(check),
            tooltip: None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::{Command, RowId};

    #[test]
    fn only_a_toggle_carries_a_check() {
        let intent = Intent::Send(Command::CancelMove(RowId::from("r")));
        let plain = MenuEntry::action("Cancel move", intent.clone());
        let toggle = MenuEntry::toggle("Hidden", (Check::On, intent));
        assert!(matches!(plain, MenuEntry::Action { checked: None, .. }));
        assert!(matches!(
            toggle,
            MenuEntry::Action {
                checked: Some(Check::On),
                ..
            }
        ));
    }

    #[test]
    fn a_tooltip_attaches_to_actions_and_unavailable_entries_only() {
        let intent = Intent::Send(Command::CancelMove(RowId::from("r")));
        let tip = || "Cancel move - Git".to_owned();
        let action = MenuEntry::action("Cancel move", intent).with_tooltip(tip());
        let off = MenuEntry::unavailable("Cancel move").with_tooltip(tip());
        assert!(matches!(action, MenuEntry::Action { tooltip: Some(text), .. } if text == tip()));
        assert!(matches!(off, MenuEntry::Unavailable { tooltip: Some(text), .. } if text == tip()));
        assert_eq!(
            MenuEntry::Separator.with_tooltip(tip()),
            MenuEntry::Separator
        );
    }
}
