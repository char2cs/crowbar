pub(crate) mod fleet;
mod held;
mod intents;
pub(crate) mod panel_loader;
pub(crate) mod results;
mod state;

pub use fleet::{
    BookError, BookFuture, HostBook, HostDesk, HostNotes, Note, PairingRequest, Presence,
};
pub(crate) use fleet::{
    Dialled, Fleet, FleetWiring, Provider, Roster, SlotWiring, StreamControl, Surface, id_words,
    relay_for, slot_for,
};
#[cfg(feature = "fake")]
pub(crate) use held::SPACES_SCOPE;
pub(crate) use held::{
    ChatPanel, Entities, Expansions, FileEntry, FolderRecord, FolderStateKind, Following, HostSlot,
    IconCache, LinkState, OPERATIONS_SCOPE, OperationRecord, OperationState, PendingRow,
    SettingScope, SettingsSlot, SpaceRecord, ThreadRecord,
};
pub(crate) use held::{DiskFiles, Files, read_text};
pub use held::{Follower, HostSpec};
pub(crate) use intents::{HeldAction, Intent, Placing};
pub(crate) use panel_loader::{
    DocumentBody, FileTarget, ReloadTarget, load_all, load_directory, tree_path,
};
pub use results::asked::Asked;
pub use results::draft_thread::DraftThread;
pub use results::file_move::FileMove;
pub use results::origin::Origin;
pub use results::outcome::{Outcome, OutcomeSink};
pub(crate) use results::plan_error::PlanError;
pub use state::ChangeSignal;
pub(crate) use state::lookup::{chat_project, folder_setup, thread_folder, workspace_root};
pub(crate) use state::{Hub, State};
