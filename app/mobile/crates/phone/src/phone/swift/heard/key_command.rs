use keymap::{Keymap, ShellCommand};
use sheet::{Modifier, Shortcut};

const JOINT: char = '+';
const SETTINGS: &str = "mod+,";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum KeyCommand {
    NewThread,
    CloseTab,
    Settings,
}

impl KeyCommand {
    const ALL: [Self; 3] = [Self::NewThread, Self::CloseTab, Self::Settings];

    #[must_use]
    pub fn of_id(id: &str) -> Option<Self> {
        Self::ALL.into_iter().find(|command| command.id() == id)
    }

    #[must_use]
    pub fn shortcut(
        self,
        keymap: &Keymap,
    ) -> Option<Shortcut> {
        let bound = self.on_the_desktop();
        let chord = bound.map_or(Some(SETTINGS), |bound| keymap.chord_of(bound))?;
        let (modifiers, key) = chord.rsplit_once(JOINT)?;
        Some(Shortcut {
            id: self.id().to_owned(),
            key: key.to_owned(),
            modifiers: modifiers.split(JOINT).filter_map(modifier).collect(),
            title: self.title().to_owned(),
        })
    }

    #[must_use]
    pub fn rebindable() -> Vec<String> {
        let bound = Self::ALL.into_iter().filter_map(Self::on_the_desktop);
        bound.map(|command| command.id().to_owned()).collect()
    }

    fn on_the_desktop(self) -> Option<ShellCommand> {
        match self {
            Self::NewThread => Some(ShellCommand::NewChat),
            Self::CloseTab => Some(ShellCommand::CloseTab),
            Self::Settings => None,
        }
    }

    fn id(self) -> &'static str {
        match self {
            Self::NewThread => "new-thread",
            Self::CloseTab => "close-tab",
            Self::Settings => "settings",
        }
    }

    fn title(self) -> &'static str {
        match self {
            Self::NewThread => "New thread",
            Self::CloseTab => "Close tab",
            Self::Settings => "Settings",
        }
    }
}

fn modifier(name: &str) -> Option<Modifier> {
    match name {
        "mod" => Some(Modifier::Command),
        "shift" => Some(Modifier::Shift),
        "alt" => Some(Modifier::Option),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_keys_are_the_desktops_and_the_id_leads_back() {
        type Case<'a> = (
            KeyCommand,
            &'a [(&'a str, &'a str)],
            &'a str,
            &'a [Modifier],
        );
        let cases: [Case<'_>; 4] = [
            (KeyCommand::Settings, &[], ",", &[Modifier::Command]),
            (KeyCommand::NewThread, &[], "n", &[Modifier::Command]),
            (KeyCommand::CloseTab, &[], "w", &[Modifier::Command]),
            (
                KeyCommand::NewThread,
                &[("agent.newChat", "mod+shift+alt+k")],
                "k",
                &[Modifier::Command, Modifier::Shift, Modifier::Option],
            ),
        ];
        for (command, changed, key, modifiers) in cases {
            let keymap = Keymap::with_overrides(changed.iter().copied());
            let shortcut = command.shortcut(&keymap).unwrap();
            assert_eq!(
                (shortcut.key.as_str(), &*shortcut.modifiers),
                (key, modifiers)
            );
            assert_eq!(KeyCommand::of_id(&shortcut.id), Some(command));
        }
        assert_eq!(KeyCommand::of_id("fly"), None);
    }
}
