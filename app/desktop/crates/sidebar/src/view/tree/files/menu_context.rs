use crate::session::MoveTarget;
use crate::session::ProjectId;

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct MenuContext {
    pub targets: Vec<MoveTarget>,
    pub running: Option<String>,
    pub space: Option<ProjectId>,
}
