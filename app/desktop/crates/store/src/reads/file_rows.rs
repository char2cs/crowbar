mod shown;

use sidebar::{Expansion, FileKind, FileRow, GitStatus};

use crate::live::ChatPanel;
use crate::live::Expansions;
use crate::live::FileEntry;
use crate::reads::file_rows::shown::Shown;

pub(crate) fn of(
    panel: &ChatPanel,
    (open, workspace): (&Expansions, &str),
) -> Vec<FileRow> {
    let shown = Shown {
        panel,
        open,
        workspace,
    };
    level(shown, "", 0)
}

fn level(
    shown: Shown<'_>,
    directory: &str,
    depth: u8,
) -> Vec<FileRow> {
    let entries = shown
        .panel
        .listings
        .get(directory)
        .map_or_default(Vec::as_slice);
    entries
        .iter()
        .flat_map(|entry| entry_rows(shown, entry, depth))
        .collect()
}

fn entry_rows(
    shown: Shown<'_>,
    entry: &FileEntry,
    depth: u8,
) -> Vec<FileRow> {
    let expansion = expansion_of(shown, entry);
    let mut rows = vec![row(entry, (expansion, depth), shown.panel)];
    if entry.is_directory() && expansion == Expansion::Expanded {
        rows.extend(level(shown, &entry.path, depth.saturating_add(1)));
    }
    rows
}

fn expansion_of(
    shown: Shown<'_>,
    entry: &FileEntry,
) -> Expansion {
    if shown.open.contains(shown.workspace, &entry.path) {
        return Expansion::Expanded;
    }
    Expansion::Collapsed
}

fn row(
    entry: &FileEntry,
    (expansion, depth): (Expansion, u8),
    panel: &ChatPanel,
) -> FileRow {
    FileRow {
        path: entry.path.clone(),
        name: entry.name.clone(),
        depth,
        kind: kind_of(entry, expansion),
        status: status_of(entry, panel),
    }
}

fn kind_of(
    entry: &FileEntry,
    expansion: Expansion,
) -> FileKind {
    if entry.is_directory() {
        return FileKind::Directory(expansion);
    }
    FileKind::File
}

fn status_of(
    entry: &FileEntry,
    panel: &ChatPanel,
) -> GitStatus {
    let (path, statuses) = (entry.path.as_str(), &panel.statuses);
    if let Some(status) = statuses.get(path) {
        return status;
    }
    if panel.ignores.ignores(path, entry.entry_kind()) {
        return GitStatus::Ignored;
    }
    if entry.is_directory()
        && let Some(status) = statuses.highest_beneath(path)
    {
        return status;
    }
    statuses.covering(path).unwrap_or(GitStatus::Clean)
}

#[cfg(test)]
mod tests {
    use indexmap::IndexMap;
    use sidebar::{ChangedFile, Changes};

    use super::*;

    const W: &str = "w";

    #[derive(Default)]
    struct Held {
        data: ChatPanel,
        expansions: Expansions,
    }

    fn rows_of(held: &Held) -> Vec<FileRow> {
        of(&held.data, (&held.expansions, W))
    }

    fn entry(
        name: &str,
        path: &str,
        kind: &str,
    ) -> FileEntry {
        FileEntry {
            name: name.into(),
            path: path.into(),
            kind: kind.into(),
        }
    }

    fn report(
        panel: &mut Held,
        reported: &[(&str, GitStatus)],
    ) {
        let files = reported
            .iter()
            .map(|(path, status)| ChangedFile {
                path: (*path).into(),
                status: *status,
                ..ChangedFile::default()
            })
            .collect();
        let working = Changes {
            files,
            ..Changes::default()
        };
        panel.data.change((working, Vec::new()));
    }

    fn panel() -> Held {
        let mut panel = Held::default();
        panel.data.listings.insert(
            String::new(),
            vec![
                entry("src", "src", "directory"),
                entry("a.txt", "a.txt", "file"),
            ],
        );
        panel
            .data
            .listings
            .insert("src".into(), vec![entry("m.rs", "src/m.rs", "file")]);
        report(
            &mut panel,
            &[
                ("a.txt", GitStatus::Untracked),
                ("src", GitStatus::Untracked),
            ],
        );
        panel
    }

    #[test]
    fn a_folded_directory_hides_its_children_and_an_unfolded_one_shows_them_deeper() {
        let mut panel = panel();
        assert_eq!(rows_of(&panel).len(), 2);
        panel.expansions.toggle(W, "src");
        let rows = rows_of(&panel);
        assert_eq!(
            rows.iter()
                .map(|row| (row.path.as_str(), row.depth))
                .collect::<Vec<_>>(),
            [("src", 0), ("src/m.rs", 1), ("a.txt", 0)]
        );
        assert_eq!(rows[0].kind, FileKind::Directory(Expansion::Expanded));
    }

    fn reporting(reported: &[(&str, GitStatus)]) -> Held {
        let mut panel = panel();
        panel.expansions.toggle(W, "src");
        report(&mut panel, reported);
        panel
    }

    #[test]
    fn status_is_inherited_from_an_untracked_directory_and_a_parent_takes_its_highest_child() {
        type Case = (&'static [(&'static str, GitStatus)], usize, GitStatus);
        const CASES: &[Case] = &[
            (&[("src", GitStatus::Untracked)], 1, GitStatus::Untracked),
            (&[("src/m.rs", GitStatus::Added)], 0, GitStatus::Added),
            (
                &[
                    ("src/m.rs", GitStatus::Untracked),
                    ("src/n.rs", GitStatus::Deleted),
                ],
                0,
                GitStatus::Deleted,
            ),
            (
                &[
                    ("src/m.rs", GitStatus::Renamed),
                    ("src/n.rs", GitStatus::Added),
                ],
                0,
                GitStatus::Renamed,
            ),
        ];
        for (reported, row, expected) in CASES {
            let panel = reporting(reported);
            assert_eq!(rows_of(&panel)[*row].status, *expected, "{reported:?}");
        }
    }

    #[test]
    fn a_path_the_gitignore_hides_reads_as_ignored_unless_git_reports_it() {
        let mut panel = panel();
        panel.expansions.toggle(W, "src");
        report(&mut panel, &[("a.txt", GitStatus::Untracked)]);
        panel.data.ignores.learn("", "src/\na.txt");
        let rows = rows_of(&panel);
        let statuses: Vec<_> = rows.iter().map(|row| row.status).collect();
        assert_eq!(
            statuses,
            [GitStatus::Ignored, GitStatus::Ignored, GitStatus::Untracked]
        );
    }

    fn reference_status(
        row: &FileRow,
        statuses: &IndexMap<String, GitStatus>,
        panel: &Held,
    ) -> GitStatus {
        let path = row.path.as_str();
        if let Some(status) = statuses.get(path) {
            return *status;
        }
        let (directory, kind) = match row.kind {
            FileKind::Directory(_) => (true, daemonapi::EntryKind::Folder),
            FileKind::File => (false, daemonapi::EntryKind::File),
        };
        if panel.data.ignores.ignores(path, kind) {
            return GitStatus::Ignored;
        }
        let inside = |changed: &str| directory && changed.starts_with(&format!("{path}/"));
        let highest = statuses
            .iter()
            .filter(|(changed, _)| inside(changed))
            .map(|(_, status)| *status)
            .max_by_key(|status| status.priority());
        if let Some(status) = highest {
            return status;
        }
        statuses
            .iter()
            .find(|(changed, _)| path.starts_with(&format!("{changed}/")))
            .map_or(GitStatus::Clean, |(_, status)| *status)
    }

    const DIRECTORIES: usize = 40;
    const PER_DIRECTORY: usize = 49;
    const REPORTS: usize = 2_000;
    const SPREAD: [GitStatus; 8] = [
        GitStatus::Untracked,
        GitStatus::Added,
        GitStatus::Renamed,
        GitStatus::Modified,
        GitStatus::StagedModified,
        GitStatus::Deleted,
        GitStatus::Clean,
        GitStatus::Ignored,
    ];

    type Reports = Vec<(String, GitStatus)>;

    fn files_in(
        directory: &str,
        prefix: &str,
    ) -> Vec<FileEntry> {
        (0..PER_DIRECTORY)
            .map(|file| {
                let name = format!("{prefix}{file:02}");
                entry(&name, &format!("{directory}/{name}"), "file")
            })
            .collect()
    }

    fn crowd(panel: &mut Held) {
        let directories: Vec<_> = (0..DIRECTORIES).map(|nth| format!("d{nth:02}")).collect();
        let tops = directories
            .iter()
            .map(|path| entry(path, path, "directory"))
            .collect();
        panel.data.listings.insert(String::new(), tops);
        for directory in &directories {
            panel.expansions.toggle(W, directory);
            panel
                .data
                .listings
                .insert(directory.clone(), files_in(directory, "f"));
        }
        let first = &directories[0];
        let nested = format!("{first}/sub");
        if let Some(inside) = panel.data.listings.get_mut(first) {
            inside.push(entry("sub", &nested, "directory"));
        }
        panel
            .data
            .listings
            .insert(nested.clone(), files_in(&nested, "g"));
        panel.expansions.toggle(W, &nested);
        panel.data.ignores.learn("", "d07/\nd11/f0*\n*.keep");
    }

    fn crowded_reports() -> Reports {
        let mut reported: Reports = (0..REPORTS)
            .map(|nth| {
                let (directory, file) = (nth * 7 % DIRECTORIES, nth * 13 % (PER_DIRECTORY + 3));
                let path = match nth % 9 {
                    0 => format!("d{directory:02}"),
                    1 => format!("d{directory:02}/sub"),
                    2 => format!("d{directory:02}/gone{nth}"),
                    _ => format!("d{directory:02}/f{file:02}"),
                };
                (path, SPREAD[nth * 5 % SPREAD.len()])
            })
            .collect();
        reported.sort_by(|left, right| left.0.cmp(&right.0));
        reported.dedup_by(|later, earlier| later.0 == earlier.0);
        let third = reported.len() / 3;
        reported.rotate_left(third);
        reported
    }

    fn crowded() -> (Held, Reports) {
        let mut panel = Held::default();
        crowd(&mut panel);
        let reported = crowded_reports();
        let borrowed: Vec<_> = reported
            .iter()
            .map(|(path, status)| (path.as_str(), *status))
            .collect();
        report(&mut panel, &borrowed);
        (panel, reported)
    }

    #[test]
    fn two_thousand_reports_over_two_thousand_entries_read_as_the_scan_over_every_report() {
        let (panel, reported) = crowded();
        let statuses: IndexMap<String, GitStatus> = reported.into_iter().collect();
        let rows = rows_of(&panel);
        assert!(rows.len() >= DIRECTORIES * (PER_DIRECTORY + 1));
        for row in &rows {
            let expected = reference_status(row, &statuses, &panel);
            assert_eq!(row.status, expected, "{}", row.path);
        }
        let shown = SPREAD
            .iter()
            .filter(|status| rows.iter().any(|row| row.status == **status))
            .count();
        assert!(shown >= 6, "the fixture must exercise the roll-ups");
    }
}
