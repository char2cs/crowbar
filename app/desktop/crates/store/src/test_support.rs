#![cfg(test)]

mod builders;
pub(crate) mod fakes;
pub(crate) mod rigs;

pub(crate) use builders::fixture::{
    ask, edit_chat, frames, local, main_panel, quiet, slot_on, state, state_on, store_of,
};
pub(crate) use builders::local_store::{local_store, local_store_on, local_store_over};
pub(crate) use builders::paired_store::{paired_store, paired_store_on};
pub(crate) use daemonapi::FakeDaemon;
pub(crate) use fakes::fake_book::{CLIENT, FakeBook, PRINT, desk, desk_on, fleet_and_desk};
pub(crate) use fakes::fake_files::{FakeFiles, notes};
pub(crate) use fakes::followed_commands::followed_commands;
pub(crate) use fakes::git_daemon::git_daemon;
pub(crate) use fakes::slow_daemon::SlowDaemon;
pub(crate) use rigs::extensions_rig::{connected, host_over};
pub(crate) use rigs::git_owned::git_owned_state;
pub(crate) use rigs::modal_rig::opening;
pub(crate) use rigs::settings_rig::{
    AGENTS, AGENTS_PUT, BOX_PROVIDERS_PATH, KILL, KILL_PATH, LEVEL_GUARDED, LEVEL_TRUSTED, Route,
    SETTINGS_PATH, SettingsRig, agents_ready, box_daemon, box_slot, ids, level,
};
pub(crate) use rigs::stream_rig::{LONGEST_WAIT, quiet_wiring};
