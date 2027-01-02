#![cfg(test)]

pub(crate) mod drive;
pub(crate) mod fixture;
pub(crate) mod gripped;
mod native;
pub(crate) mod prelude;
mod recorder;

pub(crate) use drive::open::{Floating, open, open_chat, open_floating, open_over};
pub(crate) use drive::{context_press, hover, press};
pub(crate) use drive::{measure, mount};
pub(crate) use fixture::{changes_mode, with_changes_panel};
pub(crate) use fixture::{chat, git_thread, recording_handler};
pub(crate) use native::answer_alerts_with;
pub(crate) use native::answer_choices_with;
pub(crate) use native::{answer_menus_with, labels as menu_labels};
pub(crate) use recorder::Recorder;
pub(crate) use ui::testing::Popped;
