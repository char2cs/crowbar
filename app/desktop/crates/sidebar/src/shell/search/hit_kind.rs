use crate::shell::{Row, RowKind};

/// What a search hit names: a repository, a branch or a thread.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HitKind {
    Repository,
    Branch,
    Thread,
}

impl HitKind {
    pub(crate) fn of(row: &Row) -> Option<Self> {
        match row.kind {
            RowKind::RepoHeader => Some(Self::Repository),
            RowKind::Branch if row.is_two_line() => Some(Self::Thread),
            RowKind::Branch => Some(Self::Branch),
            RowKind::Chat => Some(Self::Thread),
            RowKind::Folder => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::{Workspace, WorkspaceStatus};

    type Named = (RowKind, Option<&'static str>, Option<HitKind>);

    const CASES: [Named; 5] = [
        (RowKind::Folder, None, None),
        (RowKind::RepoHeader, None, Some(HitKind::Repository)),
        (RowKind::Branch, Some("main"), Some(HitKind::Branch)),
        (RowKind::Branch, Some("feature/x"), Some(HitKind::Thread)),
        (RowKind::Chat, None, Some(HitKind::Thread)),
    ];

    fn on_branch(branch: &str) -> Workspace {
        Workspace {
            status: WorkspaceStatus::New,
            branch: branch.into(),
            added: 0,
            deleted: 0,
            held_by_path: None,
        }
    }

    #[test]
    fn a_worktree_titled_apart_from_its_branch_is_a_thread() {
        for (kind, branch, expected) in CASES {
            let mut row = Row::new("row", kind, 0, "main");
            row.workspace = branch.map(on_branch);
            assert_eq!(HitKind::of(&row), expected, "{kind:?} {branch:?}");
        }
    }
}
