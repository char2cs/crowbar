use crate::shell::RowKind;

/// What a search hit names: a repository, a branch or a thread.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HitKind {
    Repository,
    Branch,
    Thread,
}

impl HitKind {
    pub(crate) fn of(kind: RowKind) -> Option<Self> {
        match kind {
            RowKind::RepoHeader => Some(Self::Repository),
            RowKind::Branch => Some(Self::Branch),
            RowKind::Chat => Some(Self::Thread),
            RowKind::Folder => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn folders_are_not_searchable_and_the_rest_name_their_kind() {
        assert_eq!(HitKind::of(RowKind::Folder), None);
        assert_eq!(HitKind::of(RowKind::RepoHeader), Some(HitKind::Repository));
        assert_eq!(HitKind::of(RowKind::Branch), Some(HitKind::Branch));
        assert_eq!(HitKind::of(RowKind::Chat), Some(HitKind::Thread));
    }
}
