use slotview::{Action, Menu};

use crate::session::{Intent, RowId};
use crate::view::menu::menu_entry::MenuEntry;

pub(super) fn compose(
    shown: Vec<MenuEntry>,
    (row, actions): (&RowId, &[Action]),
) -> Vec<MenuEntry> {
    Menu::compose(shown, actions, entry_key)
        .into_iter()
        .map(|entry| entry_of(entry, row))
        .collect()
}

fn entry_of(
    entry: Menu<MenuEntry>,
    row: &RowId,
) -> MenuEntry {
    let item = |action: &Action| declared_entry(action, row);
    match entry {
        Menu::Core(entry) => entry,
        Menu::Separator => MenuEntry::Separator,
        Menu::Action(action) => item(&action),
        Menu::Submenu { header, children } => submenu(&header, &children, item),
    }
}

fn submenu(
    header: &Action,
    children: &[Action],
    item: impl Fn(&Action) -> MenuEntry,
) -> MenuEntry {
    MenuEntry::Submenu {
        label: header.label.clone(),
        entries: children.iter().map(item).collect(),
    }
}

fn declared_entry(
    action: &Action,
    row: &RowId,
) -> MenuEntry {
    let live = action
        .enabled
        .then(|| MenuEntry::action(&action.label, Intent::row_item(row, action)));
    let entry = live.unwrap_or_else(|| MenuEntry::unavailable(&action.label));
    let entry = entry.with_tooltip(action.tooltip_text());
    if !action.is_destructive() {
        return entry;
    }
    entry.destructive()
}

fn entry_key(entry: &MenuEntry) -> &str {
    match entry {
        MenuEntry::Action { label, .. }
        | MenuEntry::Unavailable { label, .. }
        | MenuEntry::Submenu { label, .. } => label,
        MenuEntry::Separator => "",
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Command, Row, RowKind};

    const MANIFEST: &str = r#"[
        {"id":"git.lock","placement":"menu","on":"always","label":"Lock"},
        {"id":"git.more","placement":"menu","on":"always","label":"More"},
        {"id":"git.pull","placement":"menu","on":"always","label":"Pull","parent":"git.more"}
    ]"#;

    fn row() -> Row {
        let mut row = Row::new("c", RowKind::Folder, 1, "repo");
        row.actions = Action::read_all(MANIFEST)
            .unwrap_or_default()
            .into_iter()
            .map(|action| action.of_extension("git", "Git"))
            .collect();
        row
    }

    fn sent(
        label: &str,
        command: &Command,
    ) -> String {
        match command {
            Command::RunRowAction {
                extension, action, ..
            } => format!("{label}->{extension}/{action}"),
            _ => label.to_owned(),
        }
    }

    fn describe(entry: &MenuEntry) -> String {
        match entry {
            MenuEntry::Action {
                label,
                intent: Intent::Send(command),
                ..
            } => sent(label, command),
            MenuEntry::Action { label, .. } => label.clone(),
            MenuEntry::Unavailable { label, .. } => format!("{label} unavailable"),
            MenuEntry::Submenu { label, entries } => {
                let inner: Vec<String> = entries.iter().map(describe).collect();
                format!("{label}[{}]", inner.join(","))
            },
            MenuEntry::Separator => "---".to_owned(),
        }
    }

    fn composed(row: &Row) -> Vec<String> {
        let core = vec![MenuEntry::action("Rename", Intent::HideSidebar)];
        compose(core, (&row.id, &row.actions))
            .iter()
            .map(describe)
            .collect()
    }

    const ENABLED: [&str; 4] = [
        "Rename",
        "---",
        "Lock->git/git.lock",
        "More[Pull->git/git.pull]",
    ];
    const DISABLED: [&str; 4] = [
        "Rename",
        "---",
        "Lock unavailable",
        "More[Pull unavailable]",
    ];

    #[test]
    fn declared_actions_follow_the_core_entries_and_send_or_stay_unavailable_when_disabled() {
        for (enabled, expected) in [(true, ENABLED), (false, DISABLED)] {
            let mut row = row();
            row.actions
                .iter_mut()
                .filter(|action| action.id != "git.more")
                .for_each(|action| action.enabled = enabled);
            assert_eq!(composed(&row), expected, "{enabled}");
        }
    }
}
