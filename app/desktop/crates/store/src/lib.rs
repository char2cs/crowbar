mod model;
pub use model::{extensions, footer, slots};
mod error;
mod journal_sink;
mod store;
#[cfg(test)]
mod test_support;

pub use daemonapi::EntryKind;
pub use error::{Error, Result};
pub use model::editing::document_text::DocumentText;
pub use model::editing::documents::Documents;
pub use model::editing::language_servers::LanguageServers;
pub use model::live::{
    Asked, BookError, BookFuture, ChangeSignal, DraftThread, FileMove, Follower, HostBook,
    HostDesk, HostNotes, HostSpec, Note, Origin, Outcome, OutcomeSink, PairingRequest, Presence,
};
pub use model::sidebar::reads::owner_of::OwnerOf;
pub use model::sidebar::rows::appearance::look::UNTITLED_CHAT;
pub use model::sidebar::sidebar_commands::{
    Fetching, FileDone, FileError, Overwrite, SidebarCommands, TemplateOutcome,
};
pub use model::sidebar::sidebar_view::SidebarView;
pub use store::{
    BrowseEntry, DeviceOffer, EndpointError, FolderBrowse, FolderChoice, FolderListing, Landing,
    LinkRecovery, LocalLink, Offer, OfferState, PairingPending, PairingSession, PairingStage,
    PairingState, Ports, ProjectsLoad, ROOT_PATH, SettingsAdapter, Store, StoredTheme, SystemFonts,
    new_host_id, normalized_endpoint, remember_space, save_space_theme, space_theme, stored_theme,
};
