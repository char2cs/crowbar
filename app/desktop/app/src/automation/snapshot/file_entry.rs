use serde::Serialize;
use sidebar::{Expansion, FileKind, FileRow, GitStatus, Mode};

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct FileEntry {
    path: String,
    name: String,
    depth: u8,
    kind: &'static str,
    status: &'static str,
}

impl FileEntry {
    pub(crate) fn listed(
        section: Mode,
        rows: impl FnOnce() -> Vec<FileRow>,
    ) -> Vec<Self> {
        if section != Mode::Files {
            return Vec::new();
        }
        rows().into_iter().map(Self::of).collect()
    }

    fn of(row: FileRow) -> Self {
        Self {
            kind: kind_name(row.kind),
            status: status_name(row.status),
            path: row.path,
            name: row.name,
            depth: row.depth,
        }
    }
}

fn kind_name(kind: FileKind) -> &'static str {
    match kind {
        FileKind::File => "file",
        FileKind::Directory(Expansion::Expanded) => "open-folder",
        FileKind::Directory(Expansion::Collapsed) => "folder",
    }
}

fn status_name(status: GitStatus) -> &'static str {
    match status {
        GitStatus::Clean => "clean",
        GitStatus::Added => "added",
        GitStatus::Modified => "modified",
        GitStatus::StagedModified => "staged-modified",
        GitStatus::Renamed => "renamed",
        GitStatus::Deleted => "deleted",
        GitStatus::Untracked => "untracked",
        GitStatus::Ignored => "ignored",
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn row(
        kind: FileKind,
        status: GitStatus,
    ) -> FileRow {
        FileRow {
            path: "src/a.rs".into(),
            name: "a.rs".into(),
            depth: 1,
            kind,
            status,
        }
    }

    #[test]
    fn rows_are_listed_only_in_the_files_section_with_their_kind_and_status() {
        let rows = || {
            vec![
                row(FileKind::File, GitStatus::Modified),
                row(FileKind::Directory(Expansion::Expanded), GitStatus::Clean),
                row(
                    FileKind::Directory(Expansion::Collapsed),
                    GitStatus::Ignored,
                ),
            ]
        };
        let listed = FileEntry::listed(Mode::Files, rows);
        let seen: Vec<_> = listed.iter().map(|file| (file.kind, file.status)).collect();
        assert_eq!(
            seen,
            [
                ("file", "modified"),
                ("open-folder", "clean"),
                ("folder", "ignored")
            ]
        );
        assert_eq!(listed[0].path, "src/a.rs");
        assert_eq!(FileEntry::listed(Mode::Chats, rows), []);
        assert_eq!(FileEntry::listed(Mode::Changes, rows), []);
    }

    #[test]
    fn every_status_has_a_name() {
        let all = [
            (GitStatus::Added, "added"),
            (GitStatus::StagedModified, "staged-modified"),
            (GitStatus::Renamed, "renamed"),
            (GitStatus::Deleted, "deleted"),
            (GitStatus::Untracked, "untracked"),
        ];
        for (status, name) in all {
            assert_eq!(status_name(status), name);
        }
    }
}
