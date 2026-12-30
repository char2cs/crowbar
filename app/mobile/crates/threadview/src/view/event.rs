use sheet::Request;
use sidebar::{Command, ProjectId, RowId};

#[derive(Debug, Clone, PartialEq)]
pub enum Event {
    OpenThread { space: ProjectId, row: RowId },
    OpenPage { space: ProjectId, row: RowId },
    OpenHosts,
    OpenLevel { level: u16 },
    NewThread { command: Command },
    Held { rows: Vec<RowId> },
    Ask(Box<Request>),
}
