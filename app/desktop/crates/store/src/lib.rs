mod editing;
mod error;
pub mod extensions;
pub mod footer;
mod journal_sink;
mod live;
mod plan;
mod reads;
mod rows;
mod sidebar_commands;
mod sidebar_view;
pub mod slots;
pub mod space_scope;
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
pub use sidebar_commands::{
    FileDone, FileError, Overwrite, SidebarCommands, TemplateOutcome, ViewedMarks,
};
pub use sidebar_view::SidebarView;
pub use store::{
    Availability, BranchImport, BranchListing, BrowseEntry, DeviceOffer, FolderBrowse,
    FolderChoice, FolderListing, ImportBranch, ImportPlan, Landing, LocalLink, Offer, OfferState,
    PairingPending, PairingSession, PairingStage, PairingState, Ports, ProjectsLoad, ROOT_PATH,
    SettingsAdapter, Store, StoredTheme, SystemFonts, remember_space, save_space_theme,
    space_theme, stored_theme,
};
