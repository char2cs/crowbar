use crate::explorer::path::file_match::matching_files;
use crate::explorer::path::hidden_pattern::matches;
use crate::session::FileKind;
use crate::session::FileRow;
use crate::session::FileTreeFlag;
use crate::session::FileTreeView;
use slotview::Badges;

const ALWAYS_HIDDEN: &str = ".ds_store";
const FULL_OPACITY: f32 = 1.0;

fn is_dimmed(row: &FileRow) -> bool {
    Badges::new(&row.badges).opacity() < FULL_OPACITY
}

fn is_directory(row: &FileRow) -> bool {
    matches!(row.kind, FileKind::Directory(_))
}

fn is_dotfile(name: &str) -> bool {
    name.starts_with('.') && name.len() > 1
}

fn hides(
    row: &FileRow,
    view: &FileTreeView,
) -> bool {
    if row.name.eq_ignore_ascii_case(ALWAYS_HIDDEN) {
        return true;
    }
    if !view.flag(FileTreeFlag::Hidden) && is_dotfile(&row.name) {
        return true;
    }
    if !view.flag(FileTreeFlag::Gitignored) && is_dimmed(row) {
        return true;
    }
    let by_file = view
        .hidden_files
        .iter()
        .any(|pattern| matches(pattern, &row.path, row.kind));
    by_file
        || (is_directory(row)
            && view
                .hidden_directories
                .iter()
                .any(|pattern| matches(pattern, &row.path, row.kind)))
}

fn keep(
    row: FileRow,
    view: &FileTreeView,
    skipping: &mut Option<u8>,
) -> Option<FileRow> {
    if skipping.is_some_and(|depth| row.depth > depth) {
        return None;
    }
    *skipping = None;
    if hides(&row, view) {
        *skipping = is_directory(&row).then_some(row.depth);
        return None;
    }
    Some(row)
}

impl FileTreeView {
    #[must_use]
    pub fn listed(
        &self,
        rows: Vec<FileRow>,
        query: &str,
    ) -> Vec<FileRow> {
        let shown = matching_files(self.visible(rows), query);
        if self.compact_folders {
            return FileRow::compacted(&shown);
        }
        shown
    }

    fn visible(
        &self,
        rows: Vec<FileRow>,
    ) -> Vec<FileRow> {
        let mut skipping = None;
        rows.into_iter()
            .filter_map(|row| keep(row, self, &mut skipping))
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use slotview::{Badge, Tone};

    use super::*;
    use crate::session::Expansion;

    fn badge(
        text: Option<&str>,
        tone: Tone,
    ) -> Badge {
        Badge {
            icon: None,
            text: text.map(str::to_owned),
            tone,
            tooltip: None,
            lead: false,
            compact: false,
        }
    }

    fn modified() -> Vec<Badge> {
        vec![badge(Some("M"), Tone::Warning)]
    }

    fn ignored() -> Vec<Badge> {
        vec![badge(None, Tone::Muted)]
    }

    fn row(
        path: &str,
        depth: u8,
        kind: FileKind,
        badges: Vec<Badge>,
    ) -> FileRow {
        FileRow {
            path: path.into(),
            name: path.rsplit('/').next().unwrap_or(path).into(),
            depth,
            kind,
            badges,
        }
    }

    fn tree() -> Vec<FileRow> {
        let open = FileKind::Directory(Expansion::Expanded);
        vec![
            row(".github", 0, open, Vec::new()),
            row(".github/ci.yml", 1, FileKind::File, Vec::new()),
            row("src", 0, open, Vec::new()),
            row("src/main.rs", 1, FileKind::File, modified()),
            row("src/run.log", 1, FileKind::File, Vec::new()),
            row("src/.DS_Store", 1, FileKind::File, Vec::new()),
            row("target", 0, open, ignored()),
            row("target/out.bin", 1, FileKind::File, ignored()),
            row("vendor", 0, open, Vec::new()),
            row("vendor/lib.rs", 1, FileKind::File, Vec::new()),
            row("README.md", 0, FileKind::File, modified()),
        ]
    }

    fn paths(rows: Vec<FileRow>) -> Vec<String> {
        rows.into_iter().map(|row| row.path).collect()
    }

    fn turn_off(
        view: &mut FileTreeView,
        flag: FileTreeFlag,
    ) {
        view.shown.remove(&flag);
    }

    fn view(change: impl FnOnce(&mut FileTreeView)) -> FileTreeView {
        let mut view = FileTreeView::default();
        change(&mut view);
        view
    }

    type Setup = fn(&mut FileTreeView);
    type Case = (&'static str, Setup, &'static [&'static str]);

    fn hide_files(view: &mut FileTreeView) {
        view.hidden_files = vec!["*.log".into()];
    }

    fn hide_directories(view: &mut FileTreeView) {
        view.hidden_directories = vec!["vendor".into(), "README.md".into()];
    }

    #[test]
    fn the_settings_decide_which_rows_stay_and_children_follow_their_folder() {
        let cases: [Case; 5] = [
            ("defaults hide only OS junk", |_| {}, &["src/.DS_Store"]),
            (
                "hidden off",
                |v| turn_off(v, FileTreeFlag::Hidden),
                &[".github", ".github/ci.yml", "src/.DS_Store"],
            ),
            (
                "gitignored off",
                |v| turn_off(v, FileTreeFlag::Gitignored),
                &["src/.DS_Store", "target", "target/out.bin"],
            ),
            (
                "file patterns",
                hide_files,
                &["src/.DS_Store", "src/run.log"],
            ),
            (
                "directory patterns",
                hide_directories,
                &["src/.DS_Store", "vendor", "vendor/lib.rs"],
            ),
        ];
        for (name, setup, hidden) in cases {
            let expected: Vec<String> = paths(tree())
                .into_iter()
                .filter(|path| !hidden.contains(&path.as_str()))
                .collect();
            assert_eq!(paths(view(setup).visible(tree())), expected, "{name}");
        }
    }

    #[test]
    fn a_search_keeps_the_folders_of_what_it_finds_and_can_join_them() {
        let open = FileKind::Directory(Expansion::Expanded);
        let rows = vec![
            row("a", 0, open, Vec::new()),
            row("a/b", 1, open, Vec::new()),
            row("a/b/c.rs", 2, FileKind::File, Vec::new()),
            row("d.rs", 0, FileKind::File, Vec::new()),
        ];
        let [apart, joined] = [false, true].map(|compact_folders| FileTreeView {
            compact_folders,
            ..FileTreeView::default()
        });
        let cases = [
            (&apart, "c.rs", vec!["a", "a/b", "a/b/c.rs"]),
            (&joined, "c.rs", vec!["a/b", "a/b/c.rs"]),
            (&joined, "", vec!["a/b", "a/b/c.rs", "d.rs"]),
        ];
        for (view, query, expected) in cases {
            let listed = view.listed(rows.clone(), query);
            let paths: Vec<_> = listed.iter().map(|row| row.path.as_str()).collect();
            assert_eq!(paths, expected, "{query:?}");
        }
    }
}
