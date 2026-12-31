use sheet::{Entry, Group, Icon, Role};
use sidebar::{Check, Command, Intent, MenuEntry, Stakes};
use ui::IconName;

pub(crate) fn groups(entries: &[MenuEntry]) -> Vec<Group<Entry>> {
    grouped(entries, "")
}

pub(crate) fn picked(
    entries: &[MenuEntry],
    id: &str,
) -> Option<Intent> {
    let (path, _) = id.split_once(' ')?;
    let mut places = path.split('.').map(str::parse::<usize>);
    let first = entries.get(places.next()?.ok()?)?;
    let entry = places.try_fold(first, |entry, at| match entry {
        MenuEntry::Submenu { entries, .. } => entries.get(at.ok()?),
        _ => None,
    })?;
    let MenuEntry::Action { label, intent, .. } = entry else {
        return None;
    };
    (id_of(path, label) == id).then(|| intent.clone())
}

fn mark_of(checked: Option<Check>) -> Option<Icon> {
    (checked == Some(Check::On)).then(|| Icon::Symbol {
        name: IconName::Check.symbol(),
    })
}

fn grouped(
    entries: &[MenuEntry],
    above: &str,
) -> Vec<Group<Entry>> {
    let placed: Vec<(String, &MenuEntry)> = entries
        .iter()
        .enumerate()
        .map(|(at, entry)| (format!("{above}{at}"), entry))
        .collect();
    let parts = placed.split(|(_, entry)| **entry == MenuEntry::Separator);
    let groups = parts.map(|part| Group {
        title: None,
        entries: part
            .iter()
            .filter_map(|(path, entry)| shown(entry, path))
            .collect(),
    });
    groups.filter(|group| !group.entries.is_empty()).collect()
}

fn id_of(
    path: &str,
    label: &str,
) -> String {
    format!("{path} {label}")
}

fn shown(
    entry: &MenuEntry,
    path: &str,
) -> Option<Entry> {
    let base = |label: &str| Entry {
        id: id_of(path, label),
        title: label.to_owned(),
        detail: None,
        icon: None,
        role: Role::Plain,
        enabled: true,
        groups: Vec::new(),
    };
    match entry {
        MenuEntry::Action {
            label,
            intent,
            checked,
            ..
        } => Some(Entry {
            icon: mark_of(*checked),
            role: role_of(intent),
            ..base(label)
        }),
        MenuEntry::Unavailable { label, tooltip } => Some(Entry {
            detail: tooltip.clone(),
            enabled: false,
            ..base(label)
        }),
        MenuEntry::Submenu { label, entries } => Some(Entry {
            groups: grouped(entries, &format!("{path}.")),
            ..base(label)
        }),
        MenuEntry::Separator => None,
    }
}

fn role_of(intent: &Intent) -> Role {
    match intent {
        Intent::RequestRemoval(_)
        | Intent::RequestProjectRemoval(_)
        | Intent::Send(Command::KillAgent(_)) => Role::Dangerous,
        Intent::Ask(question) if question.stakes == Stakes::Destructive => Role::Dangerous,
        Intent::SendOnceConfirmed(asked) if asked.0.destructive => Role::Dangerous,
        _ => Role::Plain,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{MenuContext, MoveTarget, RowId, RowKind, row_menu};

    use super::*;
    use crate::test_support::rows::thread;

    fn entries() -> Vec<MenuEntry> {
        let ideas = MoveTarget {
            id: RowId::from("ideas"),
            label: "Ideas".to_owned(),
            kind: RowKind::Folder,
        };
        let context = MenuContext {
            targets: vec![ideas],
            running: Some("Sync".to_owned()),
        };
        row_menu(&thread("a", 0, "Sync"), &context)
    }

    fn titles(groups: &[Group<Entry>]) -> Vec<Vec<&str>> {
        let named = groups.iter().map(|group| {
            let entries = group.entries.iter();
            entries.map(|entry| entry.title.as_str()).collect()
        });
        named.collect()
    }

    #[test]
    fn a_rows_menu_is_the_desktops_with_a_menu_in_it() {
        let groups = groups(&entries());
        assert_eq!(
            titles(&groups),
            [
                vec!["Rename", "New folder", "New thread", "Move to…"],
                vec!["Kill agent", "Remove"],
            ]
        );
        let targets = groups.first().and_then(|group| group.entries.last());
        assert_eq!(
            targets.map(|entry| titles(&entry.groups)),
            Some(vec![vec!["Ideas"]])
        );
    }

    #[test]
    fn a_ticked_entry_shows_its_tick() {
        let ticked = |checked| MenuEntry::Action {
            label: "Git".to_owned(),
            intent: Intent::StartCreateSpace,
            checked,
            tooltip: None,
        };
        let name = "Check".to_owned();
        let cases = [
            (None, None),
            (Some(Check::Off), None),
            (Some(Check::On), Some(Icon::Symbol { name })),
        ];
        for (checked, icon) in cases {
            let groups = groups(&[ticked(checked)]);
            let shown = groups.first().and_then(|group| group.entries.first());
            assert_eq!(shown.map(|entry| &entry.icon), Some(&icon), "{checked:?}");
        }
    }

    #[test]
    fn an_entry_is_found_again_when_it_is_picked() {
        let sent = |command| Some(Intent::Send(command));
        let row = || RowId::from("a");
        let target = RowId::from("ideas");
        let cases = [
            ("0 Rename", Some(Intent::StartRename(row()))),
            ("2 New thread", sent(Command::Thread(row()))),
            ("3.0 Ideas", sent(Command::MoveTo { row: row(), target })),
            ("3 Move to…", None),
            ("0 Something else", None),
            ("3.9 Ideas", None),
            ("nothing", None),
        ];
        for (id, wanted) in cases {
            assert_eq!(picked(&entries(), id), wanted, "{id}");
        }
    }
}
