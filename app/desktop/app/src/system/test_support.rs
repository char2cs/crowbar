mod fake;
mod idle;
mod rig;

pub(crate) use fake::daemon::daemon_link::link_without_daemon;
pub(crate) use fake::daemon::daemon_options::options_without_a_daemon;
pub(crate) use fake::daemon::no_daemon::NoDaemon;
pub(crate) use fake::documents::fake_documents::{FakeDocuments, idle_editors};
pub(crate) use fake::documents::fake_servers::FakeServers;
pub(crate) use fake::documents::memory_drafts::{MemoryDraftFile, memory_drafts};
pub(crate) use fake::fake_space::FakeSpace;
pub(crate) use fake::native::file_choices::answer_choices_with;
pub(crate) use fake::native::keys_bound::keys_bound_to;
pub(crate) use fake::native::native_menus::answer_menus_with;
pub(crate) use fake::native::recording_haptics::RecordingHaptics;
pub(crate) use fake::storage::fixed_clock::FixedClock;
pub(crate) use fake::storage::memory_files::{LAYOUT_PATH, MemoryFiles};
pub(crate) use fake::storage::memory_preferences::MemoryPreferences;
pub(crate) use idle::idle_settings::idle_settings;
pub(crate) use idle::idle_source::idle_source;
pub(crate) use idle::idle_terminals::{
    heard_terminals, hosted_terminals, idle_terminals, idle_terminals_into, telling_sessions,
};
pub(crate) use idle::settled::settled;
pub(crate) use idle::terminal_layout::terminal_layout;
pub(crate) use rig::host_chat::host_chat;
pub(crate) use rig::mock_host::{
    DW_BOARD, GIT_REVIEW, git_review, git_tables, local, mock_host, mock_host_over,
};
pub(crate) use rig::shell_rig::{
    ShellRig, covered_chat, open_chat, open_chat_beside, restarted, resync, shell_rig, sync_shown,
    synced_chat,
};
