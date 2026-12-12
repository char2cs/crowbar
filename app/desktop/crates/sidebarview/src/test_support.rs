#![cfg(test)]

pub(crate) mod blank;
mod file_choices;
mod native_alerts;
mod native_menus;
pub(crate) mod open;
mod panels;
mod pointer;
pub(crate) mod prelude;
mod probe;
mod recorder;
mod rows;

pub(crate) use file_choices::answer_choices_with;
pub(crate) use native_alerts::answer_alerts_with;
pub(crate) use native_menus::{answer_menus_with, labels as menu_labels};
pub(crate) use open::{Floating, open, open_floating, open_over};
pub(crate) use panels::{changes_mode, with_changes_panel};
pub(crate) use pointer::{context_press, press};
pub(crate) use probe::{measure, mount};
pub(crate) use recorder::Recorder;
pub(crate) use rows::{chat, recording_handler};
pub(crate) use ui::testing::Popped;
