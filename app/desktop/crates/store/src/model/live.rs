mod files;
pub(crate) mod fleet;
mod held;
pub(crate) mod panel_loader;
pub(crate) mod results;
mod state;

pub(crate) use files::{DiskFiles, Files, read_text};
pub use fleet::{BookError, BookFuture, HostBook, HostDesk, HostNotes, Note, PairingRequest};
pub(crate) use fleet::{
    Dialled, Fleet, Provider, Roster, SlotWiring, StreamControl, Surface, relay_for, slot_for,
};
pub use held::HostSpec;
#[cfg(feature = "fake")]
pub(crate) use held::PROJECTS_SCOPE;
pub(crate) use held::{
    ChatRecord, Entities, FileEntry, FolderRecord, FolderStateKind, HostSlot, IconCache, Item,
    LinkState, OperationRecord, PanelState, PendingRow, ProjectRecord, SettingScope, SettingsSlot,
    ThreadRecord, WorkspaceRecord,
};
pub(crate) use panel_loader::{DocumentBody, FileTarget, ReloadTarget, load_directory, tree_path};
pub use results::draft_thread::DraftThread;
pub use results::outcome::{Outcome, OutcomeSink};
pub(crate) use results::plan_error::PlanError;
pub use state::ChangeSignal;
pub(crate) use state::lookup::{chat_project, workspace_root};
pub(crate) use state::{Hub, State};
