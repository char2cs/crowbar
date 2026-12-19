use std::sync::Arc;

use panehost::PaneTables;
use protocol::DaemonTransport;

use crate::panes::surface::kinds::extension::extension_digests::ExtensionDigests;
use crate::panes::surface::kinds::host::desktop_reports::DesktopReports;

pub(crate) struct HostInputs {
    pub(crate) transport: Arc<dyn DaemonTransport>,
    pub(crate) reports: DesktopReports,
    pub(crate) tables: PaneTables,
    pub(crate) digests: ExtensionDigests,
}
