use std::sync::Arc;

use tokio::runtime::Handle;

use crate::model::live::ChangeSignal;
use crate::model::live::Fleet;
use crate::model::live::HostDesk;
use crate::model::live::Hub;
use crate::model::live::OutcomeSink;
use crate::store::settings_core::storage::file_store::json_file::JsonFile;
use crate::store::settings_core::storage::system_fonts::SystemFonts;

pub(crate) struct Parts {
    pub(crate) file: JsonFile,
    pub(crate) hub: Arc<Hub>,
    pub(crate) handle: Handle,
    pub(crate) signal: ChangeSignal,
    pub(crate) fonts: SystemFonts,
    pub(crate) outcome: OutcomeSink,
    pub(crate) fleet: Arc<Fleet>,
    pub(crate) desk: HostDesk,
}
