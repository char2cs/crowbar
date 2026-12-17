use std::collections::BTreeMap;

use protocol::{CommandId, KeyBinding, KeyChord};

use crate::contextual_command::ContextualCommand;
use crate::project_slot::project_bindings;
use crate::shell_command::ShellCommand;
use chord::Keystroke;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Keymap {
    bound: BTreeMap<String, ShellCommand>,
}

impl Keymap {
    #[must_use]
    pub fn defaults() -> Self {
        Self::with_overrides(std::iter::empty::<(&str, &str)>())
    }

    #[must_use]
    pub fn with_overrides<I, C, K>(overrides: I) -> Self
    where
        I: IntoIterator<Item = (C, K)>,
        C: AsRef<str>,
        K: AsRef<str>,
    {
        let overrides: BTreeMap<ShellCommand, String> = overrides
            .into_iter()
            .filter_map(|(id, chord)| {
                let command = ShellCommand::parse(id.as_ref())?;
                Some((command, chord.as_ref().trim().to_lowercase()))
            })
            .collect();
        let bound = ShellCommand::all()
            .map(|command| {
                let chord = overrides
                    .get(&command)
                    .map_or_else(|| command.default_chord().to_owned(), Clone::clone);
                (command, chord)
            })
            .filter(|(_, chord)| !chord.is_empty())
            .collect::<Vec<_>>();
        Self {
            bound: claim_chords(bound, &overrides),
        }
    }

    #[must_use]
    pub fn resolve(
        &self,
        stroke: &Keystroke,
    ) -> Option<ShellCommand> {
        self.bound.get(&stroke.chord()?).copied()
    }

    #[must_use]
    pub fn chord_of(
        &self,
        command: ShellCommand,
    ) -> Option<&str> {
        self.bound
            .iter()
            .find(|(_, bound)| **bound == command)
            .map(|(chord, _)| chord.as_str())
    }

    #[must_use]
    pub fn forwarded(
        &self,
        live: &[ContextualCommand],
    ) -> Vec<KeyBinding> {
        self.bound
            .iter()
            .filter_map(|(chord, command)| {
                let keys = KeyChord::new(chord.as_str()).ok()?;
                let id = CommandId::new(command.id()).ok()?;
                Some(KeyBinding::new(keys, id))
            })
            .chain(project_bindings())
            .chain(live.iter().filter_map(|command| command.binding()))
            .collect()
    }
}

fn claim_chords(
    wanted: Vec<(ShellCommand, String)>,
    overrides: &BTreeMap<ShellCommand, String>,
) -> BTreeMap<String, ShellCommand> {
    let (chosen, defaults): (Vec<_>, Vec<_>) = wanted
        .into_iter()
        .partition(|(command, _)| overrides.contains_key(command));
    chosen
        .into_iter()
        .chain(defaults)
        .fold(BTreeMap::new(), |mut bound, (command, chord)| {
            bound.entry(chord).or_insert(command);
            bound
        })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::stroke;

    type Runs = Option<ShellCommand>;
    type Override = (&'static str, &'static str);

    #[test]
    fn defaults_resolve_typed_chords() {
        const CASES: &[(&str, Runs)] = &[
            ("mod+t", Some(ShellCommand::NewTab)),
            ("mod+shift+t", Some(ShellCommand::ReopenClosedTab)),
            ("mod+w", Some(ShellCommand::CloseTab)),
            ("mod+=", Some(ShellCommand::ZoomChatIn)),
            ("mod+-", Some(ShellCommand::ZoomChatOut)),
            ("mod+0", Some(ShellCommand::ZoomChatReset)),
            ("mod+/", Some(ShellCommand::ToggleEditor)),
            ("mod+shift+p", None),
            ("mod+,", None),
            ("mod+s", None),
            ("t", None),
        ];
        let keymap = Keymap::defaults();
        for &(chord, runs) in CASES {
            assert_eq!(keymap.resolve(&stroke(chord)), runs, "{chord}");
        }
    }

    #[test]
    fn overrides_move_unbind_and_free_the_default_that_held_the_chord() {
        const CASES: &[(Override, &str, Runs)] = &[
            (
                ("tabs.new", "mod+shift+k"),
                "mod+shift+k",
                Some(ShellCommand::NewTab),
            ),
            (("tabs.new", "mod+shift+k"), "mod+t", None),
            (("tabs.new", ""), "mod+t", None),
            (("editor.save", "mod+s"), "mod+s", None),
            (
                ("agent.newChat", "mod+t"),
                "mod+t",
                Some(ShellCommand::NewChat),
            ),
            (("panes.toggleEditor", "mod+shift+i"), "mod+/", None),
            (
                ("panes.toggleEditor", "mod+shift+i"),
                "mod+shift+i",
                Some(ShellCommand::ToggleEditor),
            ),
            (
                ("agent.toggleViewMode", "mod+/"),
                "mod+/",
                Some(ShellCommand::ToggleEditor),
            ),
        ];
        for &(chosen, typed, expected) in CASES {
            let keymap = Keymap::with_overrides([chosen]);
            assert_eq!(keymap.resolve(&stroke(typed)), expected, "{chosen:?}");
        }
    }

    #[test]
    fn a_command_names_its_bound_chord() {
        const CASES: &[(ShellCommand, Option<&str>)] = &[
            (ShellCommand::NewTerminal, Some("mod+j")),
            (ShellCommand::NewBrowser, Some("mod+shift+b")),
        ];
        let keymap = Keymap::defaults();
        for &(command, chord) in CASES {
            assert_eq!(keymap.chord_of(command), chord, "{command:?}");
        }
    }

    #[test]
    fn forwarded_bindings_cover_the_bound_shell_commands_and_the_project_slots() {
        let keymap = Keymap::with_overrides([("tabs.new", "")]);
        let bindings = keymap.forwarded(&[]);
        let commands: Vec<&str> = bindings.iter().map(|b| b.command().as_str()).collect();
        assert!(commands.contains(&"tabs.closeActive"));
        assert!(commands.contains(&"agent.zoomIn"));
        assert!(bindings.iter().any(|binding| {
            (binding.keys().as_str(), binding.command().as_str()) == ("mod+/", "panes.toggleEditor")
        }));
        assert!(!commands.contains(&"tabs.new"));
        assert!(commands.contains(&"navigation.selectProject.1"));
        assert!(
            !commands.contains(&"search.open"),
            "a modal covers the shell"
        );
        let live = keymap.forwarded(&[ContextualCommand::Search]);
        assert!(
            live.iter().any(|b| b.command().as_str() == "search.open"),
            "a showing surface forwards its chord"
        );
        assert!(bindings.iter().all(|b| !b.keys().as_str().contains(' ')));
    }
}
