use gpui::TestAppContext;
use keymap::ShellCommand;
use protocol::PaneId;

use crate::shell::shell_view::test_support::{Opened, in_modal, listed, register, run};

pub(super) fn with_modal(cx: &mut TestAppContext) -> (Opened, PaneId) {
    let mut opened = listed(cx);
    let chat = opened.pane.clone();
    register(&mut opened, &chat);
    run(&mut opened, ShellCommand::NewTab);
    let composing = in_modal(&opened).expect("the modal");
    register(&mut opened, &composing);
    (opened, composing)
}
