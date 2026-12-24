use std::collections::BTreeMap;

use protocol::{CommandId, KeyBinding, KeyChord};

use crate::contextual_command::ContextualCommand;
use crate::extension::{Bound, ExtensionCommand};
use crate::shell_command::ShellCommand;
use crate::shell_command::project_bindings;
use chord::Keystroke;

const RENAMED: [(&str, &str); 1] = [("navigation.sidebarGit", "git.showChanges")];

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Keymap {
    bound: BTreeMap<String, Bound>,
    commands: Vec<ExtensionCommand>,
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
        Self::with_extensions(overrides, &[])
    }

    #[must_use]
    pub fn with_extensions<I, C, K>(
        overrides: I,
        commands: &[ExtensionCommand],
    ) -> Self
    where
        I: IntoIterator<Item = (C, K)>,
        C: AsRef<str>,
        K: AsRef<str>,
    {
        let (retired, current): (Vec<_>, Vec<_>) = overrides
            .into_iter()
            .map(|(id, chord)| (id.as_ref().to_owned(), chord.as_ref().trim().to_lowercase()))
            .partition(|(id, _)| RENAMED.iter().any(|(old, _)| old == id));
        let overrides: BTreeMap<String, String> = retired
            .into_iter()
            .map(|(id, chord)| (current_id(&id).to_owned(), chord))
            .chain(current)
            .collect();
        let shell = ShellCommand::all()
            .map(|command| (Bound::Shell(command), command.default_chord().to_owned()));
        let extension = commands.iter().map(|command| {
            (
                Bound::Extension(command.id.clone()),
                command.chord.trim().to_lowercase(),
            )
        });
        let wanted = shell
            .chain(extension)
            .map(|(bound, chord)| {
                let chord = overrides.get(bound.id()).cloned().unwrap_or(chord);
                (bound, chord)
            })
            .filter(|(_, chord)| !chord.is_empty())
            .collect::<Vec<_>>();
        Self {
            bound: claim_chords(wanted, &overrides),
            commands: commands.to_vec(),
        }
    }

    #[must_use]
    pub fn resolve(
        &self,
        stroke: &Keystroke,
    ) -> Option<ShellCommand> {
        match self.bound.get(&stroke.chord()?)? {
            Bound::Shell(command) => Some(*command),
            Bound::Extension(_) => None,
        }
    }

    #[must_use]
    pub fn resolve_extension(
        &self,
        stroke: &Keystroke,
    ) -> Option<&ExtensionCommand> {
        match self.bound.get(&stroke.chord()?)? {
            Bound::Extension(id) => self.extension_command(id),
            Bound::Shell(_) => None,
        }
    }

    #[must_use]
    pub fn extension_command(
        &self,
        id: &str,
    ) -> Option<&ExtensionCommand> {
        self.commands.iter().find(|command| command.id == id)
    }

    #[must_use]
    pub fn chord_of(
        &self,
        command: ShellCommand,
    ) -> Option<&str> {
        self.bound
            .iter()
            .find(|(_, bound)| **bound == Bound::Shell(command))
            .map(|(chord, _)| chord.as_str())
    }

    #[must_use]
    pub fn forwarded(
        &self,
        live: &[ContextualCommand],
    ) -> Vec<KeyBinding> {
        self.bound
            .iter()
            .filter_map(|(chord, bound)| {
                let keys = KeyChord::new(chord.as_str()).ok()?;
                let id = CommandId::new(bound.id()).ok()?;
                Some(KeyBinding::new(keys, id))
            })
            .chain(project_bindings())
            .chain(live.iter().filter_map(|command| command.binding()))
            .collect()
    }
}

fn current_id(id: &str) -> &str {
    RENAMED
        .iter()
        .find(|(retired, _)| *retired == id)
        .map_or(id, |(_, current)| current)
}

fn claim_chords(
    wanted: Vec<(Bound, String)>,
    overrides: &BTreeMap<String, String>,
) -> BTreeMap<String, Bound> {
    let (chosen, defaults): (Vec<_>, Vec<_>) = wanted
        .into_iter()
        .partition(|(bound, _)| overrides.contains_key(bound.id()));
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
    use crate::extension::Opens;
    use crate::test_support::stroke;

    type Runs = Option<ShellCommand>;
    type Override = (&'static str, &'static str);
    type Typed = (Override, &'static str, Option<&'static str>);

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

    fn git_commands() -> Vec<ExtensionCommand> {
        let command = |id: &str, chord: &str, opens: Option<Opens>| ExtensionCommand {
            extension: "git".to_owned(),
            id: id.to_owned(),
            chord: chord.to_owned(),
            opens,
        };
        vec![
            command(
                "git.openReview",
                "",
                Some(Opens::IdeTab("review".to_owned())),
            ),
            command(
                "git.showChanges",
                "mod+3",
                Some(Opens::Sidebar("changes".to_owned())),
            ),
            command("git.sync", "mod+shift+g", None),
        ]
    }

    fn resolved_id(
        keymap: &Keymap,
        chord: &str,
    ) -> Option<String> {
        let command = keymap.resolve_extension(&stroke(chord))?;
        Some(command.id.clone())
    }

    #[test]
    fn extension_commands_join_the_table_on_their_manifest_chords() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("mod+3", Some("git.showChanges")),
            ("mod+shift+g", Some("git.sync")),
            ("mod+1", None),
        ];
        let keymap = Keymap::with_extensions(std::iter::empty::<(&str, &str)>(), &git_commands());
        for &(chord, id) in CASES {
            assert_eq!(resolved_id(&keymap, chord).as_deref(), id, "{chord}");
        }
        assert_eq!(keymap.resolve(&stroke("mod+3")), None);
        assert_eq!(
            keymap.resolve(&stroke("mod+1")),
            Some(ShellCommand::SidebarChats)
        );
        let without = Keymap::defaults();
        assert_eq!(without.resolve_extension(&stroke("mod+3")), None);
        assert_eq!(without.resolve(&stroke("mod+3")), None);
    }

    #[test]
    fn a_user_override_moves_an_extension_command_and_a_retired_id_follows_it() {
        const CASES: &[Typed] = &[
            (
                ("git.showChanges", "mod+shift+c"),
                "mod+shift+c",
                Some("git.showChanges"),
            ),
            (("git.showChanges", "mod+shift+c"), "mod+3", None),
            (
                ("navigation.sidebarGit", "mod+shift+c"),
                "mod+shift+c",
                Some("git.showChanges"),
            ),
            (("git.showChanges", ""), "mod+3", None),
            (("git.openReview", "mod+3"), "mod+3", Some("git.openReview")),
            (("git.sync", "mod+t"), "mod+t", Some("git.sync")),
        ];
        for &(chosen, typed, expected) in CASES {
            let keymap = Keymap::with_extensions([chosen], &git_commands());
            assert_eq!(
                resolved_id(&keymap, typed).as_deref(),
                expected,
                "{chosen:?}"
            );
        }
        let taken = Keymap::with_extensions([("git.sync", "mod+t")], &git_commands());
        assert_eq!(taken.resolve(&stroke("mod+t")), None);
    }

    #[test]
    fn a_current_override_beats_a_retired_one_for_the_same_command() {
        let stored = [
            ("navigation.sidebarGit", "mod+shift+c"),
            ("git.showChanges", "mod+shift+d"),
        ];
        let keymap = Keymap::with_extensions(stored, &git_commands());
        assert_eq!(
            resolved_id(&keymap, "mod+shift+d").as_deref(),
            Some("git.showChanges")
        );
        assert_eq!(resolved_id(&keymap, "mod+shift+c"), None);
    }

    #[test]
    fn a_default_never_takes_a_chord_from_an_override_whichever_the_owner() {
        let keymap = Keymap::with_extensions([("tabs.new", "mod+3")], &git_commands());
        assert_eq!(keymap.resolve(&stroke("mod+3")), Some(ShellCommand::NewTab));
        assert_eq!(resolved_id(&keymap, "mod+3"), None);
    }

    #[test]
    fn extension_commands_forward_their_chords_and_are_found_by_id_with_or_without_one() {
        let keymap = Keymap::with_extensions(std::iter::empty::<(&str, &str)>(), &git_commands());
        let bindings = keymap.forwarded(&[]);
        let forwarded = |id: &str| {
            bindings
                .iter()
                .find(|binding| binding.command().as_str() == id)
                .map(|binding| binding.keys().as_str().to_owned())
        };
        assert_eq!(forwarded("git.showChanges").as_deref(), Some("mod+3"));
        assert_eq!(forwarded("git.openReview"), None);
        assert!(forwarded("navigation.sidebarGit").is_none());
        let found = keymap
            .extension_command("git.openReview")
            .map(|command| command.opens.clone());
        assert_eq!(found, Some(Some(Opens::IdeTab("review".to_owned()))));
        assert_eq!(keymap.extension_command("git.ghost"), None);
    }
}
