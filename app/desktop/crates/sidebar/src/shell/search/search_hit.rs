use crate::shell::{HitKind, HostId, Mark, ProjectId, RowId};

/// A repository, branch or thread that matched a search, with the space it lives in.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SearchHit {
    pub kind: HitKind,
    pub host: HostId,
    pub project: ProjectId,
    pub row: RowId,
    pub title: String,
    pub detail: String,
    pub mark: Mark,
}
