#![cfg(test)]

mod fake_book;
mod fake_files;
mod fixture;
pub(crate) mod followed_commands;
mod local_store;
mod once_dial;
mod paired_store;
mod settings_rig;
mod slow_daemon;
mod store_rig;

pub(crate) use daemonapi::FakeDaemon;
pub(crate) use fake_book::{CLIENT, FakeBook, PRINT, desk, desk_on, fleet_and_desk};
pub(crate) use fake_files::{FakeFiles, notes};
pub(crate) use fixture::{
    ask, edit_chat, frames, local, main_panel, quiet, state, state_on, store_of,
};
pub(crate) use followed_commands::followed_commands;
pub(crate) use local_store::{local_store, local_store_on};
pub(crate) use once_dial::OnceDial;
pub(crate) use paired_store::{paired_store, paired_store_on};
pub(crate) use settings_rig::{
    AGENTS, AGENTS_PUT, BOX_PROVIDERS_PATH, KILL, KILL_PATH, LEVEL_GUARDED, LEVEL_TRUSTED,
    SETTINGS_PATH, SettingsRig, agents_ready, box_daemon, box_slot, ids, level,
};
pub(crate) use slow_daemon::SlowDaemon;
pub(crate) use store_rig::StoreRig;
