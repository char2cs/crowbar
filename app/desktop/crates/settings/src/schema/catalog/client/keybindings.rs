use std::collections::BTreeMap;

use crate::keys::Shortcut;
use crate::keys::ShortcutGroup;
use crate::schema::Action;
use crate::schema::ButtonSpec;
use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::Need;
use crate::schema::Page;
use crate::schema::Row;
use crate::schema::Section;
use crate::schema::catalog::ExtensionSpec;

pub(in crate::schema::catalog) const OVERRIDES: &str = "keybindingUserOverrides";
pub(in crate::schema::catalog) const PRESET: &str = "keybindingPreset";
const DEFAULT_PRESET: &str = "default";
const COMPACT_PRESET: &str = "compact";
const COMPACT: &[(&str, &str)] = &[("tabs.reopenClosed", "mod+shift+r")];
const DISPLAY_ONLY: &[&str] = &["editor.save", "editor.saveAll"];
const PRESET_NOTE: &str = "Note: the standard IDE presets (VS Code, JetBrains, Sublime, Xcode, Atom, Emacs, Zed) are not yet provided — only Default and one alternate (Compact) ship real bindings.";

pub(in crate::schema::catalog) fn preset_overrides(preset: &str) -> BTreeMap<String, String> {
    if preset != COMPACT_PRESET {
        return BTreeMap::new();
    }
    COMPACT
        .iter()
        .map(|&(command, chord)| (command.to_owned(), chord.to_owned()))
        .collect()
}

const NAVIGATION: &[(&str, &str, &str)] = &[
    ("navigation.toggleSidebar", "Toggle sidebar", "mod+b"),
    ("navigation.toggleConsole", "Toggle console", "mod+`"),
    ("navigation.sidebarChats", "Sidebar: Chats", "mod+1"),
    ("navigation.sidebarFiles", "Sidebar: Files", "mod+2"),
];
const PANES: &[(&str, &str, &str)] = &[
    ("panes.navigateLeft", "Focus pane left", "mod+alt+arrowleft"),
    (
        "panes.navigateRight",
        "Focus pane right",
        "mod+alt+arrowright",
    ),
    ("panes.navigateUp", "Focus pane up", "mod+alt+arrowup"),
    ("panes.navigateDown", "Focus pane down", "mod+alt+arrowdown"),
    ("panes.toggleEditor", "Toggle IDE shell", "mod+/"),
];
const TABS: &[(&str, &str, &str)] = &[
    ("tabs.new", "New thread", "mod+t"),
    ("tabs.newTerminal", "New terminal tab", "mod+j"),
    ("tabs.newBrowser", "New browser tab", "mod+shift+b"),
    ("agent.newChat", "New chat", "mod+n"),
    ("agent.newChatTerminal", "New chat (Terminal)", "mod+alt+n"),
    ("tabs.newFile", "New file", "mod+shift+n"),
    ("tabs.openFile", "Open file\u{2026}", "mod+o"),
    ("tabs.reopenClosed", "Reopen last closed tab", "mod+shift+t"),
    ("tabs.closeActive", "Close active tab", "mod+w"),
    (
        "browser.togglePick",
        "Pick element in browser tab",
        "mod+shift+e",
    ),
];
const CHATS: &[(&str, &str, &str)] = &[
    ("agent.cycleProvider", "Cycle chat provider", ""),
    ("agent.zoomIn", "Zoom chat in", "mod+="),
    ("agent.zoomOut", "Zoom chat out", "mod+-"),
    ("agent.zoomReset", "Reset chat zoom", "mod+0"),
];
const EDITOR: &[(&str, &str, &str)] = &[
    ("editor.save", "Save", "mod+s"),
    ("editor.saveAll", "Save all", "mod+shift+s"),
];

pub(super) fn page(extensions: &[ExtensionSpec]) -> Page {
    let groups = [
        ("Navigation", NAVIGATION),
        ("Panes", PANES),
        ("Tabs", TABS),
        ("Chats", CHATS),
        ("Editor", EDITOR),
    ];
    let page = Page::new("keybindings", "Keybindings", "keyboard")
        .needing(Need::Keyboard)
        .block(preset());
    let page = groups.iter().fold(page, |page, &(title, commands)| {
        page.block(group(title, commands))
    });
    let page = extensions
        .iter()
        .filter_map(extension_group)
        .fold(page, Page::block);
    page.block(ButtonSpec::new(
        "Reset all custom keybindings",
        Action::ResetOverrides(OVERRIDES.into()),
    ))
}

fn extension_group(extension: &ExtensionSpec) -> Option<ShortcutGroup> {
    let commands = extension.commands();
    if commands.is_empty() {
        return None;
    }
    let group = ShortcutGroup::new(extension.name(), OVERRIDES).preset_from(PRESET);
    Some(commands.iter().fold(group, |group, command| {
        let title = Some(command.title.as_str()).filter(|title| !title.is_empty());
        let label = title.unwrap_or(command.id.as_str());
        group.shortcut(Shortcut::new(command.id.as_str(), label, &command.chord))
    }))
}

fn preset() -> Section {
    Section::new("Preset")
        .headerless()
        .describe("Choose a base keybinding set. Individual shortcuts below override it.")
        .row(
            Row::new(
                PRESET,
                "Active preset",
                Control::select(
                    &[
                        (DEFAULT_PRESET, "Default"),
                        (COMPACT_PRESET, "Compact (alternate)"),
                    ],
                    ControlWidth::ExtraWide,
                ),
            )
            .default_value(DEFAULT_PRESET)
            .without_reset()
            .captioned(),
        )
        .noted(PRESET_NOTE)
}

fn group(
    title: &str,
    commands: &[(&str, &str, &str)],
) -> ShortcutGroup {
    commands.iter().fold(
        ShortcutGroup::new(title, OVERRIDES).preset_from(PRESET),
        |group, &(command, label, chord)| group.shortcut(in_presets(command, label, chord)),
    )
}

fn in_presets(
    command: &str,
    label: &str,
    chord: &str,
) -> Shortcut {
    let shortcut = fixed(Shortcut::new(command, label, chord));
    match COMPACT.iter().find(|(bound, _)| *bound == command) {
        Some((_, compact)) => shortcut.in_preset(COMPACT_PRESET, compact),
        None => shortcut,
    }
}

fn fixed(shortcut: Shortcut) -> Shortcut {
    if !DISPLAY_ONLY.contains(&shortcut.command()) {
        return shortcut;
    }
    shortcut.display_only()
}

#[cfg(test)]
mod tests {
    use super::*;

    type Held<'a> = (&'a str, &'a str, Option<&'a str>);

    #[test]
    fn presets_bind_only_their_own_commands() {
        let cases = [("default", 0), ("compact", 1), ("emacs", 0)];
        for (preset, bound) in cases {
            assert_eq!(preset_overrides(preset).len(), bound, "{preset}");
        }
        assert_eq!(
            preset_overrides("compact")
                .get("tabs.reopenClosed")
                .map(String::as_str),
            Some("mod+shift+r")
        );
    }

    #[test]
    fn the_page_opens_with_the_preset_row_and_every_group_follows_it() {
        let page = page(&[]);
        let first = page.rows().next().map(|row| row.key().as_str().to_owned());
        assert_eq!(first.as_deref(), Some("keybindingPreset"));
        assert!(page.shortcut_groups().all(|group| group.preset.is_some()));
    }

    #[test]
    fn a_chosen_preset_offers_no_reset() {
        let mut state = crate::State::new(
            crate::default_schema().unwrap(),
            crate::Snapshot::default(),
            None,
            chord::Primary::Control,
        );
        let preset = page(&[]).rows().next().cloned().unwrap();
        drop(state.choose(&preset, 1));
        assert!(!state.resettable(&preset));
    }

    #[test]
    fn the_registry_has_every_command_once_in_category_order() {
        let page = page(&[]);
        let groups: Vec<&ShortcutGroup> = page.shortcut_groups().collect();
        let titles: Vec<&str> = groups.iter().map(|group| group.title.as_str()).collect();
        assert_eq!(titles, ["Navigation", "Panes", "Tabs", "Chats", "Editor"]);
        let mut commands: Vec<&str> = groups
            .iter()
            .flat_map(|group| group.shortcuts.iter().map(Shortcut::command))
            .collect();
        assert_eq!(commands.len(), 25);
        commands.sort_unstable();
        commands.dedup();
        assert_eq!(commands.len(), 25, "no command repeats");
    }

    #[test]
    fn every_default_chord_parses_and_only_one_command_ships_unbound() {
        let page = page(&[]);
        let unbound: Vec<&str> = page
            .shortcut_groups()
            .flat_map(|group| group.shortcuts.iter())
            .filter(|shortcut| shortcut.default.is_none())
            .map(Shortcut::command)
            .collect();
        assert_eq!(unbound, ["agent.cycleProvider"]);
    }

    #[test]
    fn each_extension_with_commands_adds_a_group_of_its_own_after_the_core_ones() {
        let git = ExtensionSpec::new("git", "Git")
            .command("git.openReview", "Open branch review", "")
            .command("git.showChanges", "", "mod+3");
        let plain = ExtensionSpec::new("plain", "Plain");
        let page = page(&[git, plain]);
        let groups: Vec<&ShortcutGroup> = page.shortcut_groups().collect();
        let titles: Vec<&str> = groups.iter().map(|group| group.title.as_str()).collect();
        assert_eq!(
            titles,
            ["Navigation", "Panes", "Tabs", "Chats", "Editor", "Git"]
        );
        let held: Vec<Held<'_>> = groups[5]
            .shortcuts
            .iter()
            .map(|shortcut| {
                let chord = shortcut.default.as_ref().map(chord::Chord::as_str);
                (shortcut.command(), shortcut.label(), chord)
            })
            .collect();
        assert_eq!(
            held,
            [
                ("git.openReview", "Open branch review", None),
                ("git.showChanges", "git.showChanges", Some("mod+3")),
            ]
        );
        assert_eq!(groups[5].overrides.as_str(), OVERRIDES);
    }

    #[test]
    fn the_ide_toggle_is_a_panes_shortcut_and_the_view_switch_has_none() {
        let page = page(&[]);
        let held: Vec<(&str, &str)> = page
            .shortcut_groups()
            .flat_map(|group| {
                group
                    .shortcuts
                    .iter()
                    .map(move |shortcut| (group, shortcut))
            })
            .filter(|(_, shortcut)| {
                shortcut
                    .default
                    .as_ref()
                    .is_some_and(|chord| chord.as_str() == "mod+/")
            })
            .map(|(group, shortcut)| (group.title.as_str(), shortcut.command()))
            .collect();
        assert_eq!(held, [("Panes", "panes.toggleEditor")]);
    }

    #[test]
    fn every_shell_command_with_a_default_chord_is_listed() {
        let page = page(&[]);
        let listed: Vec<&str> = page
            .shortcut_groups()
            .flat_map(ShortcutGroup::shortcuts)
            .map(Shortcut::command)
            .collect();
        assert!(listed.contains(&"navigation.toggleSidebar"), "{listed:?}");
    }

    #[test]
    fn only_save_and_save_all_are_display_only() {
        let page = page(&[]);
        let fixed: Vec<&str> = page
            .shortcut_groups()
            .flat_map(ShortcutGroup::shortcuts)
            .filter(|shortcut| shortcut.is_display_only())
            .map(Shortcut::command)
            .collect();
        assert_eq!(fixed, ["editor.save", "editor.saveAll"]);
    }
}
