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
