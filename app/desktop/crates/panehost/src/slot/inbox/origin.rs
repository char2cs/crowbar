use protocol::PaneId;

use crate::slot::inbox::host::host_report::HostReport;
use crate::slot::inbox::message::ipc_message::IpcMessage;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Origin {
    Page(IpcMessage),
    Host { pane: PaneId, report: HostReport },
}
