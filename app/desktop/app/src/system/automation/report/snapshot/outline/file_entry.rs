use serde::Serialize;
use sidebar::{Expansion, FileKind, FileRow, Mode};

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct FileEntry {
    path: String,
    name: String,
    depth: u8,
    kind: &'static str,
    badges: Vec<String>,
}

impl FileEntry {
    pub(crate) fn listed(
        section: &Mode,
        rows: impl FnOnce() -> Vec<FileRow>,
    ) -> Vec<Self> {
        if *section != Mode::Files {
            return Vec::new();
        }
        rows().into_iter().map(Self::of).collect()
    }

    fn of(row: FileRow) -> Self {
        Self {
            kind: kind_name(row.kind),
            badges: row
                .badges
                .into_iter()
                .filter_map(|badge| badge.text)
                .collect(),
            path: row.path,
            name: row.name,
            depth: row.depth,
        }
    }
}

fn kind_name(kind: FileKind) -> &'static str {
    match kind {
        FileKind::File => "file",
        FileKind::Unreadable => "unreadable",
        FileKind::Directory(Expansion::Expanded) => "open-folder",
        FileKind::Directory(Expansion::Collapsed) => "folder",
    }
}

#[cfg(test)]
mod tests {
    use serde::de::DeserializeOwned;

    use super::*;

    fn badge<T: DeserializeOwned>(text: Option<&str>) -> T {
        serde_json::from_value(serde_json::json!({
            "text": text,
            "tone": "muted",
            "lead": false,
            "compact": false,
        }))
        .unwrap()
    }

    fn row(
        kind: FileKind,
        badges: &[Option<&str>],
    ) -> FileRow {
        FileRow {
            path: "src/a.rs".into(),
            name: "a.rs".into(),
            depth: 1,
            kind,
            badges: badges.iter().copied().map(badge).collect(),
        }
    }

    #[test]
    fn rows_are_listed_only_in_the_files_section_with_their_kind_and_badge_texts() {
        let rows = || {
            vec![
                row(FileKind::File, &[Some("M"), Some("+3")]),
                row(FileKind::Directory(Expansion::Expanded), &[]),
                row(FileKind::Directory(Expansion::Collapsed), &[None]),
            ]
        };
        let listed = FileEntry::listed(&Mode::Files, rows);
        let seen: Vec<_> = listed
            .iter()
            .map(|file| (file.kind, file.badges.clone()))
            .collect();
        assert_eq!(
            seen,
            [
                ("file", vec!["M".to_owned(), "+3".to_owned()]),
                ("open-folder", vec![]),
                ("folder", vec![])
            ]
        );
        assert_eq!(listed[0].path, "src/a.rs");
        assert_eq!(FileEntry::listed(&Mode::Chats, rows), []);
        let panel = Mode::Extension(sidebar::ExtensionPanel::new("git", "changes"));
        assert_eq!(FileEntry::listed(&panel, rows), []);
    }
}
