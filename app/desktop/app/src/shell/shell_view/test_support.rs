mod boot;
mod command;
mod opened;
mod pane;
mod rig;
mod space;

pub(super) use boot::{
    PLACED, open_shell_over, open_shell_to, open_shell_unsettled, open_started_shell,
    own_keyboard_by_page, placed, ready, start, with_terminal,
};
pub(crate) use boot::{open_shell, open_shell_keeping, open_shell_restoring};
pub(super) use command::keys_of;
pub(crate) use command::run;
pub(super) use command::{review_command, run_extension};
pub(crate) use opened::Opened;
pub(super) use pane::{
    composer, keys_after, open_panel, page_focuses, panes_of, pictured, register_chat,
    shown_and_focused, tabs_of, tell, tell_shell, view_of, visibility_of,
};
pub(crate) use pane::{in_modal, register};
pub(super) use rig::shell_rig;
#[cfg(feature = "automation")]
pub(crate) use space::connected;
pub(super) use space::{
    OTHER, SPACE, drop_row, empty_space, list_tabs, open_chats, strip, switch_to, tab_of, tabs,
};
pub(crate) use space::{listed, with_changes_panel};
