#![cfg(test)]

mod extensions_rig;
mod fake_book;
mod fake_files;
mod fixture;
pub(crate) mod followed_commands;
mod git_daemon;
mod git_owned;
mod local_store;
mod paired_store;
mod settings_rig;
mod slow_daemon;
pub(crate) mod stream_rig;

pub(crate) use daemonapi::FakeDaemon;
pub(crate) use extensions_rig::{connected, host_over};
pub(crate) use fake_book::{CLIENT, FakeBook, PRINT, desk, desk_on, fleet_and_desk};
pub(crate) use fake_files::{FakeFiles, notes};
pub(crate) use fixture::{frames, local, quiet, slot_on, state, state_on, store_of};
pub(crate) use followed_commands::followed_commands;
pub(crate) use git_daemon::git_daemon;
pub(crate) use git_owned::git_owned_state;
pub(crate) use local_store::{local_store, local_store_on};
pub(crate) use paired_store::{paired_store, paired_store_on};
pub(crate) use settings_rig::{
    AGENTS, AGENTS_PUT, BOX_PROVIDERS_PATH, KILL, KILL_PATH, LEVEL_GUARDED, LEVEL_TRUSTED,
    SETTINGS_PATH, SettingsRig, agents_ready, box_daemon, box_slot, ids, level,
};
pub(crate) use slow_daemon::SlowDaemon;
