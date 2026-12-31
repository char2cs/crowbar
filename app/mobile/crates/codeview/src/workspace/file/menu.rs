use sheet::{Entry, Group, Role};
use sidebar::{FileAction, FileEntry, Intent};

pub(crate) const SHARE: &str = "Share…";

type Placed<'a> = (usize, &'a Option<FileEntry>);

pub(crate) fn groups(entries: &[Option<FileEntry>]) -> Vec<Group<Entry>> {
    let placed: Vec<Placed<'_>> = entries.iter().enumerate().collect();
    let parts = placed.split(|(_, entry)| entry.is_none());
    let groups = parts.map(|part| Group {
        title: None,
        entries: part.iter().filter_map(shown).collect(),
    });
    groups.filter(|group| !group.entries.is_empty()).collect()
}

pub(crate) fn share_group() -> Group<Entry> {
    Group {
        title: None,
        entries: vec![plain(SHARE)],
    }
}

fn shown((at, entry): &Placed<'_>) -> Option<Entry> {
    let (label, action) = entry.as_ref()?;
    Some(entry_of((*at, label), action))
}

pub(crate) fn picked(
    entries: &[Option<FileEntry>],
    id: &str,
) -> Option<FileAction> {
    let mut named = entries.iter().enumerate();
    named.find_map(|(at, entry)| {
        let (label, action) = entry.as_ref()?;
        (id_of((at, label)) == id).then(|| action.clone())
    })
}

fn id_of((at, label): (usize, &str)) -> String {
    format!("{at} {label}")
}

fn entry_of(
    place: (usize, &str),
    action: &FileAction,
) -> Entry {
    Entry {
        id: id_of(place),
        role: role_of(action),
        ..plain(place.1)
    }
}

fn plain(title: &str) -> Entry {
    Entry {
        id: title.to_owned(),
        title: title.to_owned(),
        detail: None,
        icon: None,
        role: Role::Plain,
        enabled: true,
        groups: Vec::new(),
    }
}

const fn role_of(action: &FileAction) -> Role {
    match action {
        FileAction::Do(Intent::RequestFileDelete { .. }) => Role::Dangerous,
        FileAction::Do(_) | FileAction::CopyText(..) => Role::Plain,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{FileKind, MenuScope, file_items};

    use super::*;

    #[test]
    fn a_line_parts_two_groups_and_only_deleting_is_dangerous() {
        let groups = groups(&file_items(("a.rs", FileKind::File), &MenuScope::default()));
        assert_eq!(groups.len(), 3);
        let entries = groups.iter().flat_map(|group| &group.entries);
        let risky = entries.filter(|entry| entry.role == Role::Dangerous);
        let risky: Vec<_> = risky.map(|entry| entry.title.as_str()).collect();
        assert_eq!(risky, ["Delete"]);
    }

    #[test]
    fn an_entry_is_found_again_only_where_it_stood() {
        let entries = file_items(("a.rs", FileKind::File), &MenuScope::default());
        let properties = FileAction::Do(Intent::ShowProperties("a.rs".to_owned()));
        let cases = [
            ("2 Properties", Some(properties)),
            ("1 Properties", None),
            ("3 ", None),
            ("99 Open", None),
            ("Open", None),
        ];
        for (id, wanted) in cases {
            assert_eq!(picked(&entries, id), wanted, "{id}");
        }
    }
}
