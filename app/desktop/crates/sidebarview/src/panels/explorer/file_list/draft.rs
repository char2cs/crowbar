use sidebar::FileRow;

#[derive(Debug, Clone, Copy)]
pub(super) struct Draft {
    pub(super) at: usize,
    pub(super) depth: u8,
}

impl Draft {
    pub(super) fn beneath(
        rows: &[FileRow],
        dir: &str,
    ) -> Option<Self> {
        if dir.is_empty() {
            return Some(Self { at: 0, depth: 0 });
        }
        let owner = rows.iter().position(|row| row.path == dir)?;
        let depth = rows.get(owner)?.depth.saturating_add(1);
        Some(Self {
            at: owner + 1,
            depth,
        })
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Expansion, FileKind, GitStatus};

    use super::*;

    fn directory(
        path: &str,
        depth: u8,
    ) -> FileRow {
        FileRow {
            path: path.into(),
            name: path.into(),
            depth,
            kind: FileKind::Directory(Expansion::Expanded),
            status: GitStatus::Clean,
        }
    }

    #[test]
    fn a_draft_sits_right_below_its_directory_one_level_down() {
        let rows = [directory("docs", 0), directory("docs/api", 1)];
        let root = Draft::beneath(&rows, "").expect("the root");
        assert_eq!((root.at, root.depth), (0, 0));
        let nested = Draft::beneath(&rows, "docs/api").expect("a nested directory");
        assert_eq!((nested.at, nested.depth), (2, 2));
        assert!(Draft::beneath(&rows, "gone").is_none());
    }
}
