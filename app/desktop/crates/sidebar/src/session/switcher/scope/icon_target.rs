use crate::session::chats::RowId;
use crate::session::switcher::scope::ProjectId;

#[derive(Debug, Clone, PartialEq, Eq, Hash, PartialOrd, Ord)]
pub enum IconTarget {
    Space(ProjectId),
    Repo(RowId),
}
