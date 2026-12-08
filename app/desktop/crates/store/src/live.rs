mod draft_thread;
mod files;
pub(crate) mod fleet;
mod held;
mod outcome;
pub(crate) mod panel_loader;
mod plan_error;
mod state;

pub use draft_thread::DraftThread;
pub(crate) use files::{DiskFiles, Files, read_text};
pub use fleet::{BookError, BookFuture, HostBook, HostDesk, HostNotes, Note, PairingRequest};
pub(crate) use fleet::{
    Dialled, Fleet, Provider, Roster, StreamControl, Surface, relay_for, slot_for,
};
#[cfg(feature = "fake")]
pub(crate) use held::PROJECTS_SCOPE;
pub(crate) use held::{
    ChatPanel, ChatRecord, Entities, Expansions, FileEntry, FolderRecord, Following, HostSlot,
    IconCache, Item, LinkState, OperationRecord, PendingRow, PlacementAnswer, ProjectRecord,
    RepoRecord, SettingsSlot, WorkspaceRecord,
};
pub use held::{Follower, HostSpec};
pub use outcome::{Outcome, OutcomeSink};
pub(crate) use panel_loader::{DocumentBody, FileTarget, ReloadTarget, load_directory, tree_path};
pub(crate) use plan_error::PlanError;
pub use state::ChangeSignal;
pub(crate) use state::{Hub, State, chat_project, workspace_root};
