use crate::session::{Activity, HitKind, HitTarget, HostId, Mark, ProjectId, RowId};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SearchHit {
    pub kind: HitKind,
    pub host: HostId,
    pub project: ProjectId,
    pub row: RowId,
    pub title: String,
    pub detail: String,
    pub mark: Mark,
    pub target: HitTarget,
    pub activity: Activity,
    pub lead_icon: Option<String>,
}
