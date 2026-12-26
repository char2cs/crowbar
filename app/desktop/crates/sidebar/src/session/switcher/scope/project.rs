use crate::session::chats::Mark;
use crate::session::daemons::HostId;
use crate::session::switcher::scope::ProjectId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Project {
    pub id: ProjectId,
    pub name: String,
    pub mark: Mark,
    pub host: HostId,
}
