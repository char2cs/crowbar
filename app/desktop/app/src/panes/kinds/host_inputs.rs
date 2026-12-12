use std::sync::Arc;

use panehost::PaneTables;
use protocol::DaemonTransport;

use crate::panes::kinds::desktop_reports::DesktopReports;
use crate::panes::kinds::extension_digests::ExtensionDigests;

pub(crate) struct HostInputs {
    pub(crate) transport: Arc<dyn DaemonTransport>,
    pub(crate) reports: DesktopReports,
    pub(crate) tables: PaneTables,
    pub(crate) digests: ExtensionDigests,
}
