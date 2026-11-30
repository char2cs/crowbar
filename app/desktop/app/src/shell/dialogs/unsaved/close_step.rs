use protocol::PaneId;

use crate::shell::dialogs::unsaved::closing::Closing;

#[derive(Debug, PartialEq)]
pub(crate) enum CloseStep<Pending> {
    Run(Closing, Vec<PaneId>),
    Wait(Pending),
    Ask(Pending),
    Stop,
}
