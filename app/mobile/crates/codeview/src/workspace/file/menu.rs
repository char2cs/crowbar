use sheet::{Entry, Group, Icon, Role};
use sidebar::{ClipMode, Command, FileAction, FileEntry, Intent, NewEntry};
use ui::IconName;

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

pub(crate) fn share() -> Entry {
    plain((SHARE, Some(IconName::ShareNetwork)))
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
        ..plain((place.1, icon_of(action)))
    }
}

fn plain((title, icon): (&str, Option<IconName>)) -> Entry {
    Entry {
        id: title.to_owned(),
        title: title.to_owned(),
        detail: None,
        icon: icon.map(Icon::of),
        role: Role::Plain,
        enabled: true,
        groups: Vec::new(),
    }
}

const fn icon_of(action: &FileAction) -> Option<IconName> {
    match action {
        FileAction::CopyText(..) => Some(IconName::Link),
        FileAction::Do(Intent::Send(command)) => icon_of_command(command),
        FileAction::Do(intent) => icon_of_intent(intent),
    }
}

const fn icon_of_command(command: &Command) -> Option<IconName> {
    match command {
        Command::OpenFile(_) => Some(IconName::FileText),
        Command::CopyFileContent { .. } => Some(IconName::Copy),
        Command::CreateEnvTemplate { .. } => Some(IconName::FilePlus),
        Command::UploadFile { .. } => Some(IconName::UploadSimple),
        Command::RefreshDirectory { .. } => Some(IconName::ArrowClockwise),
        Command::OpenAllFiles { .. } => Some(IconName::FolderOpen),
        Command::CollapseDirectory { .. } => Some(IconName::CaretDoubleUp),
        Command::OpenTerminalAt { .. } => Some(IconName::TerminalWindow),
        Command::GenerateImage { .. } => Some(IconName::Image),
        Command::RemoveFolderFromWorkspace { .. } => Some(IconName::FolderMinus),
        Command::DuplicateFile { .. } => Some(IconName::CopySimple),
        _ => None,
    }
}

const fn icon_of_intent(intent: &Intent) -> Option<IconName> {
    match intent {
        Intent::StartFileCreate { entry, .. } => Some(match entry {
            NewEntry::File => IconName::FilePlus,
            NewEntry::Folder => IconName::FolderPlus,
        }),
        Intent::StageFile { mode, .. } => Some(match mode {
            ClipMode::Copy => IconName::Copy,
            ClipMode::Cut => IconName::Scissors,
        }),
        Intent::PasteFiles { .. } => Some(IconName::DownloadSimple),
        Intent::ShowProperties(_) => Some(IconName::Info),
        Intent::StartFileRename(_) => Some(IconName::PencilSimple),
        Intent::RequestFileDelete { .. } => Some(IconName::Trash),
        _ => None,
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
