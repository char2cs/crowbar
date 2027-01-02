use sheet::{Entry, Group, Icon, Role};
use sidebar::{Check, Intent, MenuEntry};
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

fn icon_of(
    entry: &MenuEntry,
    checked: Option<Check>,
) -> Option<Icon> {
    let mark = (checked == Some(Check::On)).then_some(IconName::Check);
    let own = || entry.icon().and_then(IconName::named);
    mark.or_else(own).map(Icon::of)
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
    let danger = entry.is_destructive().then_some(Role::Dangerous);
    let role = danger.unwrap_or(Role::Plain);
    let base = |label: &str| Entry {
        id: id_of(path, label),
        title: label.to_owned(),
        detail: None,
        icon: icon_of(entry, None),
        role: Role::Plain,
        enabled: true,
        groups: Vec::new(),
    };
    match entry {
        MenuEntry::Action { label, checked, .. } => Some(Entry {
            icon: icon_of(entry, *checked),
            role,
            ..base(label)
        }),
        MenuEntry::Unavailable { label, tooltip, .. } => Some(Entry {
            role,
            detail: tooltip.clone(),
            enabled: false,
            ..base(label)
        }),
        MenuEntry::Submenu { label, entries, .. } => Some(Entry {
            groups: grouped(entries, &format!("{path}.")),
            ..base(label)
        }),
        MenuEntry::Separator => None,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, MenuContext, MoveTarget, RowId, RowKind, row_menu, whole_row_menu};
    use slotview::Action;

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

    const GIT_MANIFEST: &str =
        include_str!("../../../../../../extensions/git/crowbar.extension.yaml");

    fn declared_by_git(id: &str) -> String {
        let from = GIT_MANIFEST.split_once(&format!("- {{ id: {id},"));
        let (_, rest) = from.expect("the manifest declares it");
        let (flow, _) = rest.split_once("\n    - ").expect("another follows it");
        format!("{{ id: {id},{flow}")
    }

    fn json_of(flow: &str) -> String {
        let quoted = flow.split_inclusive(['{', '}', ',', ':']).map(|piece| {
            let word = piece.trim_end_matches(['{', '}', ',', ':']);
            let mark = &piece[word.len()..];
            match word.trim() {
                "" => mark.to_owned(),
                "true" => format!("true{mark}"),
                word => format!("\"{word}\"{mark}"),
            }
        });
        quoted.collect()
    }

    #[test]
    fn gits_own_discard_is_red_and_last() {
        let declared = format!("[{}]", json_of(&declared_by_git("git.discard")));
        let mut row = thread("a", 0, "Sync");
        row.actions = Action::read_all(&declared).expect("the declaration is read");
        let context = MenuContext {
            targets: Vec::new(),
            running: None,
        };
        let entries = MenuEntry::destructive_last(whole_row_menu(&row, &context));
        let groups = groups(&entries);
        let last = groups.last().and_then(|group| group.entries.last());
        let last = last.expect("the menu has entries");
        assert_eq!((last.title.as_str(), last.role), ("Discard…", Role::Dangerous));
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
    fn every_entry_of_a_row_has_its_icon() {
        const ICONS: [(&str, IconName); 9] = [
            ("Rename", IconName::PencilSimple),
            ("New folder", IconName::FolderPlus),
            ("New thread", IconName::ChatsCircle),
            ("Move to…", IconName::FolderOpen),
            ("Ideas", IconName::Folder),
            ("Notes", IconName::ChatsCircle),
            ("Cancel move", IconName::XCircle),
            ("Kill agent", IconName::Skull),
            ("Remove", IconName::Trash),
        ];
        let target = |label: &str, kind| MoveTarget {
            id: RowId::from(label),
            label: label.to_owned(),
            kind,
        };
        let context = MenuContext {
            targets: vec![
                target("Ideas", RowKind::Folder),
                target("Notes", RowKind::Chat),
            ],
            running: Some("Sync".to_owned()),
        };
        let mut row = thread("a", 0, "Sync");
        row.pending_move = Some("Ideas".to_owned());
        let listed = groups(&row_menu(&row, &context));
        let entries: Vec<_> = listed.iter().flat_map(|group| &group.entries).collect();
        let inner = entries.iter().flat_map(|entry| &entry.groups);
        let inner = inner.flat_map(|group| &group.entries);
        let all: Vec<_> = entries.iter().copied().chain(inner).collect();
        assert_eq!(all.len(), ICONS.len());
        for (title, icon) in ICONS {
            let found = all.iter().find(|entry| entry.title == title);
            let found = found.and_then(|entry| entry.icon.clone());
            assert_eq!(found, Some(Icon::of(icon)), "{title}");
        }
    }

    #[test]
    fn a_ticked_entry_shows_its_tick_and_any_other_its_own_icon() {
        let ticked = |(icon, checked): (Option<&str>, _)| MenuEntry::Action {
            label: "Git".to_owned(),
            icon: icon.map(str::to_owned),
            intent: Intent::StartCreateSpace,
            checked,
            tooltip: None,
            destructive: false,
        };
        let cases = [
            ((None, None), None),
            ((Some("lock"), None), Some(IconName::Lock)),
            ((Some("no-such-icon"), None), None),
            ((Some("lock"), Some(Check::Off)), Some(IconName::Lock)),
            ((Some("lock"), Some(Check::On)), Some(IconName::Check)),
        ];
        for (entry, icon) in cases {
            let icon = icon.map(Icon::of);
            let groups = groups(&[ticked(entry)]);
            let shown = groups.first().and_then(|group| group.entries.first());
            assert_eq!(shown.map(|entry| &entry.icon), Some(&icon), "{entry:?}");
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
