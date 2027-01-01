use serde_json::Value;
use sheet::Request;
use sidebar::{Command, HostId, ProjectId, RowId};
use store::Outcome;
use store::extensions::ModalOpening;

#[derive(Debug, Clone, PartialEq)]
pub enum Event {
    OpenThread {
        space: ProjectId,
        row: RowId,
    },
    OpenPage {
        space: ProjectId,
        row: RowId,
    },
    OpenHosts,
    EditTheme {
        space: ProjectId,
    },
    PairAgain {
        host: HostId,
    },
    OpenLevel {
        level: u16,
    },
    NewThread {
        command: Command,
    },
    Held {
        rows: Vec<RowId>,
    },
    Ask(Box<Request>),
    Problem {
        title: String,
        reason: String,
    },
    OpenDialog(Box<ModalOpening>),
    CloseDialog,
    Follow(Box<Outcome>),
    FollowUp {
        extension: String,
        space: Option<String>,
        then: Value,
    },
}
