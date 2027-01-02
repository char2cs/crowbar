use slotview::Action;

use crate::session::{Command, Intent, Stakes};
use crate::view::menu::check::Check;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum MenuEntry {
    Action {
        label: String,
        icon: Option<String>,
        intent: Intent,
        checked: Option<Check>,
        tooltip: Option<String>,
        destructive: bool,
    },
    Separator,
    Unavailable {
        label: String,
        icon: Option<String>,
        tooltip: Option<String>,
        destructive: bool,
    },
    Submenu {
        label: String,
        icon: Option<String>,
        entries: Vec<MenuEntry>,
    },
}

impl MenuEntry {
    pub fn action(
        label: &str,
        intent: Intent,
    ) -> Self {
        Self::Action {
            label: label.to_owned(),
            icon: None,
            intent,
            checked: None,
            tooltip: None,
            destructive: false,
        }
    }

    pub fn unavailable(label: &str) -> Self {
        Self::Unavailable {
            label: label.to_owned(),
            icon: None,
            tooltip: None,
            destructive: false,
        }
    }

    #[must_use]
    pub fn with_icon(
        mut self,
        name: &str,
    ) -> Self {
        if let Self::Action { icon, .. }
        | Self::Unavailable { icon, .. }
        | Self::Submenu { icon, .. } = &mut self
        {
            *icon = Some(name.to_owned());
        }
        self
    }

    pub fn icon(&self) -> Option<&str> {
        match self {
            Self::Action { icon, .. }
            | Self::Unavailable { icon, .. }
            | Self::Submenu { icon, .. } => icon.as_deref(),
            Self::Separator => None,
        }
    }

    #[must_use]
    pub fn with_tooltip(
        mut self,
        text: String,
    ) -> Self {
        if let Self::Action { tooltip, .. } | Self::Unavailable { tooltip, .. } = &mut self {
            *tooltip = Some(text);
        }
        self
    }

    pub(super) fn declared_by(
        mut self,
        action: &Action,
    ) -> Self {
        self = self.with_tooltip(action.tooltip_text());
        if let Some(icon) = &action.icon {
            self = self.with_icon(icon);
        }
        if action.is_destructive() {
            self = self.destructive();
        }
        self
    }

    #[must_use]
    pub fn destructive(mut self) -> Self {
        if let Self::Action { destructive, .. } | Self::Unavailable { destructive, .. } = &mut self
        {
            *destructive = true;
        }
        self
    }

    pub fn is_destructive(&self) -> bool {
        match self {
            Self::Action {
                intent,
                destructive,
                ..
            } => *destructive || destroys(intent),
            Self::Unavailable { destructive, .. } => *destructive,
            Self::Separator | Self::Submenu { .. } => false,
        }
    }

    pub fn destructive_last(entries: Vec<Self>) -> Vec<Self> {
        let (last, first): (Vec<Self>, Vec<Self>) =
            entries.into_iter().partition(Self::is_destructive);
        first
            .into_iter()
            .chain([Self::Separator])
            .chain(last)
            .collect()
    }

    pub fn toggle(
        label: &str,
        (check, intent): (Check, Intent),
    ) -> Self {
        Self::Action {
            label: label.to_owned(),
            icon: None,
            intent,
            checked: Some(check),
            tooltip: None,
            destructive: false,
        }
    }
}

fn destroys(intent: &Intent) -> bool {
    match intent {
        Intent::RequestRemoval(_)
        | Intent::RequestProjectRemoval(_)
        | Intent::Send(Command::KillAgent(_)) => true,
        Intent::Ask(question) => question.stakes == Stakes::Destructive,
        Intent::SendOnceConfirmed(asked) => asked.0.destructive,
        _ => false,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowId;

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

    #[test]
    fn whatever_can_be_read_can_have_an_icon() {
        let submenu = MenuEntry::Submenu {
            label: "More".into(),
            icon: None,
            entries: Vec::new(),
        };
        let keep = MenuEntry::action("Keep", Intent::Keep(RowId::from("r")));
        let cases = [
            (keep, Some("check")),
            (MenuEntry::unavailable("Lock"), Some("check")),
            (submenu, Some("check")),
            (MenuEntry::Separator, None),
        ];
        for (entry, icon) in cases {
            assert_eq!(entry.icon(), None, "{entry:?}");
            assert_eq!(entry.with_icon("check").icon(), icon);
        }
    }

    #[test]
    fn what_is_destructive_comes_last() {
        let row = || RowId::from("r");
        let kill = Command::KillAgent(row());
        let cases = [
            (MenuEntry::action("Keep", Intent::Keep(row())), false),
            (
                MenuEntry::action("Remove", Intent::RequestRemoval(row())),
                true,
            ),
            (MenuEntry::action("Kill", Intent::Send(kill)), true),
            (MenuEntry::unavailable("Lock"), false),
            (MenuEntry::unavailable("Discard").destructive(), true),
        ];
        for (entry, is_last) in cases {
            let plain = MenuEntry::unavailable("Plain");
            let listed = MenuEntry::destructive_last(vec![entry.clone(), plain]);
            assert_eq!(listed.last() == Some(&entry), is_last, "{entry:?}");
        }
    }
}
