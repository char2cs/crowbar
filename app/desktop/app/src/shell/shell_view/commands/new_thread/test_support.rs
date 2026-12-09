use gpui::TestAppContext;
use keymap::ShellCommand;
use protocol::{PaneId, Params};
use settings::{Key, Value, Write as _};
use sidebar::ProjectId;
use store::DraftThread;

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::{OTHER, in_modal, listed, register, run, switch_to};
use crate::shell::shell_view::tests::{Opened, SPACE};

pub(super) fn surface(params: &Params) -> Option<&str> {
    params.get("surface")
}

pub(super) fn terminal_first(opened: &mut Opened) {
    opened.space.prefer_terminal();
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, _| {
        let backend = shell.settings_backend().expect("settings");
        let key = Key::new("chatIsDefaultPresentation");
        backend.set(&key, Value::Bool(false)).expect("stored");
    });
    opened.window.run_until_parked();
}

pub(super) fn created(
    opened: &mut Opened,
    (space, chat): (&str, &str),
) {
    let draft = DraftThread {
        id: chat.into(),
        project: space.into(),
        repo: String::new(),
        workspace: format!("{space}-home"),
        parent: String::new(),
    };
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_data_outcome(store::Outcome::ComposeChat(draft), window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn thread_rows(
    shell: &ShellView,
    space: &str,
) -> usize {
    let view = shell.data.view(store::Follower::MAIN);
    let tree = ::sidebar::ActiveSpace::tree(&view, &ProjectId::from(space));
    tree.rows
        .iter()
        .filter(|row| row.label == "New thread")
        .count()
}

pub(super) fn send_the_ask(
    opened: &mut Opened,
    space: &str,
) {
    let sent = opened.streams.spawn(async {});
    opened.streams.block_on(sent).unwrap();
    opened.window.run_until_parked();
    let rows = opened
        .shell
        .read_with(&opened.window, |shell, _| thread_rows(shell, space));
    assert_eq!(rows, 1, "a thread was asked for");
}

pub(super) fn modal_with_a_terminal(cx: &mut TestAppContext) -> (Opened, PaneId) {
    let mut opened = listed(cx);
    terminal_first(&mut opened);
    let chat = opened.pane.clone();
    register(&mut opened, &chat);
    run(&mut opened, ShellCommand::NewTab);
    created(&mut opened, (SPACE, "c9"));
    let composing = in_modal(&opened).expect("the modal");
    register(&mut opened, &composing);
    (opened, composing)
}

pub(super) fn empty_terminal_space(cx: &mut TestAppContext) -> Opened {
    let mut opened = listed(cx);
    terminal_first(&mut opened);
    switch_to(&mut opened, OTHER);
    opened
}

pub(super) fn awaiting(params: &Params) -> [Option<&str>; 3] {
    ["threadId", "awaiting", "surface"].map(|key| params.get(key))
}
