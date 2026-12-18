mod model;
pub(crate) use model::sidebar_model;
use model::{editing, live};
pub use model::{extensions, footer, slots};
mod error;
mod journal_sink;
pub use store::space_scope;
mod store;
#[cfg(test)]
mod test_support;

pub use daemonapi::EntryKind;
pub use editing::documents::Documents;
pub use editing::language_servers::LanguageServers;
pub use error::{Error, Result};
pub use live::{
    BookError, BookFuture, ChangeSignal, DraftThread, HostBook, HostDesk, HostNotes, HostSpec,
    Note, Outcome, OutcomeSink, PairingRequest,
};
pub use sidebar_model::reads::owner_of::OwnerOf;
pub use sidebar_model::sidebar_commands::{
    FileDone, FileError, Overwrite, SidebarCommands, TemplateOutcome,
};
pub use sidebar_model::sidebar_view::SidebarView;
pub use store::{
    BrowseEntry, DeviceOffer, FolderBrowse, FolderChoice, FolderListing, Landing, LocalLink, Offer,
    OfferState, PairingPending, PairingSession, PairingStage, PairingState, Ports, ProjectsLoad,
    ROOT_PATH, SettingsAdapter, Store, StoredTheme, SystemFonts, remember_space, save_space_theme,
    space_theme, stored_theme,
};
