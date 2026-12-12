use ui::IconName;

use sidebar::{Expansion, Lock, Row, RowKind};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum RowGlyph {
    Mark,
    Icon(IconName),
}

impl RowGlyph {
    pub(crate) fn of(
        row: &Row,
        expansion: Expansion,
    ) -> Option<Self> {
        match row.kind {
            RowKind::RepoHeader => Some(Self::Mark),
            RowKind::Folder if row.owner.is_some() && row.mark.is_some() => Some(Self::Mark),
            RowKind::Folder => Some(Self::folder(expansion)),
            RowKind::Branch if row.lock == Lock::Locked => Some(Self::Icon(IconName::LockFill)),
            RowKind::Branch | RowKind::Chat => None,
        }
    }

    fn folder(expansion: Expansion) -> Self {
        let name = match expansion {
            Expansion::Expanded => IconName::FolderOpenDuotone,
            Expansion::Collapsed => IconName::FolderDuotone,
        };
        Self::Icon(name)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::{Activity, Workspace, WorkspaceStatus, Worktree};

    fn working_repo() -> Row {
        let mut row = Row::new("r", RowKind::RepoHeader, 0, "demo");
        row.activity = Activity::Working;
        row
    }

    fn folder() -> Row {
        Row::new("f", RowKind::Folder, 1, "src")
    }

    fn locked_branch() -> Row {
        let mut row = Row::new("b", RowKind::Branch, 1, "main");
        row.lock = Lock::Locked;
        row
    }

    fn worktree_branch() -> Row {
        let mut row = Row::new("b", RowKind::Branch, 1, "main");
        row.worktree = Worktree::Owned;
        row
    }

    fn merged_branch() -> Row {
        let mut row = worktree_branch();
        row.workspace = Some(Workspace {
            status: WorkspaceStatus::PrMerged,
            branch: "x".into(),
            added: 0,
            deleted: 0,
            held_by_path: None,
        });
        row
    }

    fn chat() -> Row {
        Row::new("c", RowKind::Chat, 1, "hi")
    }

    type Case = (&'static str, fn() -> Row, Expansion, Option<RowGlyph>);

    const CASES: &[Case] = &[
        (
            "a working repository keeps its mark",
            working_repo,
            Expansion::Expanded,
            Some(RowGlyph::Mark),
        ),
        (
            "closed folder",
            folder,
            Expansion::Collapsed,
            Some(RowGlyph::Icon(IconName::FolderDuotone)),
        ),
        (
            "open folder",
            folder,
            Expansion::Expanded,
            Some(RowGlyph::Icon(IconName::FolderOpenDuotone)),
        ),
        (
            "a locked branch keeps the lock",
            locked_branch,
            Expansion::Expanded,
            Some(RowGlyph::Icon(IconName::LockFill)),
        ),
        (
            "a thread with its own worktree has none",
            worktree_branch,
            Expansion::Expanded,
            None,
        ),
        (
            "nor does one with a pull request",
            merged_branch,
            Expansion::Expanded,
            None,
        ),
        ("nor does a chat", chat, Expansion::Expanded, None),
    ];

    #[test]
    fn only_repositories_folders_and_locked_branches_have_a_glyph() {
        for (name, build, expansion, expected) in CASES {
            assert_eq!(RowGlyph::of(&build(), *expansion), *expected, "{name}");
        }
    }
}
