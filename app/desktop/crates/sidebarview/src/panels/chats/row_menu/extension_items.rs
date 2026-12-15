use sidebar::{Command, Intent, MenuContext, OwnerValues, Row};
use slotview::{Action, Menu};

use crate::overlays::MenuEntry;

pub(super) fn compose(
    shown: Vec<MenuEntry>,
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    Menu::compose(shown, &row.actions, entry_key)
        .into_iter()
        .map(|entry| entry_of(entry, row, context))
        .collect()
}

fn entry_of(
    entry: Menu<MenuEntry>,
    row: &Row,
    context: &MenuContext,
) -> MenuEntry {
    let item = |action: &Action| declared_entry(action, row, context);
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
    row: &Row,
    context: &MenuContext,
) -> MenuEntry {
    let Some(space) = context.space.clone().filter(|_| action.enabled) else {
        return MenuEntry::unavailable(&action.label).with_tooltip(action.tooltip_text());
    };
    let command = Command::OwnerAction {
        space,
        folder: Some(row.id.clone()),
        extension: action.extension.clone(),
        action: action.id.clone(),
        values: Box::new(OwnerValues::bare()),
    };
    MenuEntry::action(&action.label, Intent::Send(command)).with_tooltip(action.tooltip_text())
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
    use sidebar::RowKind;

    use super::*;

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
            Command::OwnerAction {
                space,
                extension,
                action,
                ..
            } => format!("{label}->{extension}/{action}@{}", space.as_str()),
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

    fn composed(space: Option<&str>) -> Vec<String> {
        let core = vec![MenuEntry::action("Rename", Intent::HideSidebar)];
        let context = MenuContext {
            space: space.map(Into::into),
            ..MenuContext::default()
        };
        compose(core, &row(), &context)
            .iter()
            .map(describe)
            .collect()
    }

    const WITH_SPACE: [&str; 4] = [
        "Rename",
        "---",
        "Lock->git/git.lock@s",
        "More[Pull->git/git.pull@s]",
    ];
    const WITHOUT_SPACE: [&str; 4] = [
        "Rename",
        "---",
        "Lock unavailable",
        "More[Pull unavailable]",
    ];

    #[test]
    fn declared_actions_follow_the_core_entries_and_send_or_stay_unavailable_with_the_space() {
        for (space, expected) in [(Some("s"), WITH_SPACE), (None, WITHOUT_SPACE)] {
            assert_eq!(composed(space), expected, "{space:?}");
        }
    }
}
