pub(crate) mod device;
pub(crate) mod file;

use std::rc::Rc;
use std::sync::Arc;

use store::extensions::HostExtensionSet;

use crate::shell::ports::device::clock::Clock;
use crate::shell::ports::device::haptics::Haptics;
use crate::shell::ports::device::quit::Quit;
use crate::shell::ports::file::byte_source::ByteSource;
use crate::shell::ports::file::document_sources::DocumentSources;
use crate::shell::ports::file::draft_files::DraftFiles;
use crate::shell::ports::file::preferences_store::PreferencesStore;

pub(crate) struct Ports {
    pub(crate) clock: Arc<dyn Clock>,
    pub(crate) bytes: Arc<dyn ByteSource>,
    pub(crate) preferences: Arc<dyn PreferencesStore>,
    pub(crate) haptics: Rc<dyn Haptics>,
    pub(crate) quit: Quit,
    pub(crate) drafts: DraftFiles,
    pub(crate) documents: DocumentSources,
    pub(crate) layout_clock: Rc<dyn layoutview::Clock>,
    pub(crate) extensions: Arc<HostExtensionSet>,
}
