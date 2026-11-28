use layout::Command;
use protocol::PaneId;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Closing {
    Panes(Vec<Command>),
    Departed(Vec<Command>),
    Rescue(Vec<Command>, Vec<PaneId>),
    Window,
}
