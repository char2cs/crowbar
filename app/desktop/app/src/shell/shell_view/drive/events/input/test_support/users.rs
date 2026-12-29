use gpui::VisualTestContext;
use keymap::ShellCommand;
use layout::{Edge, Placement};
use layoutview::LayoutEvent;
use protocol::PaneId;
use ui::testing::covered;
use webview::PageEvent;

use super::agent::{SECOND, hears};
use super::spot::holes;
use super::{Summon, click_on, press_address_bar, press_into_the_page, summon};
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::pips::test_support::{float, tabs};
use crate::shell::shell_view::test_support::{Opened, in_modal, open_panel, register, run};
use crate::system::test_support::open_chat;

fn with_an_editor(opened: &mut Opened) {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.open_spec(PaneSpec::editor("t1", "src/a.ts"), cx);
    });
    opened.window.run_until_parked();
}

pub(crate) fn beside_an_editor(opened: &mut Opened) {
    with_an_editor(opened);
    press_into_the_page(opened);
}

fn in_another_chat(opened: &mut Opened) {
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, cx| {
        open_chat(&mut shell.state, "t2");
        shell.refresh(cx);
    });
    opened.window.run_until_parked();
    let second = focused(opened).expect("the second chat");
    register(opened, &second);
}

fn float_window_tab(
    opened: &mut Opened,
    at: usize,
) -> VisualTestContext {
    let tab = tabs(opened)[at];
    float(opened, tab)
}

fn in_a_floating_chat(opened: &mut Opened) {
    in_another_chat(opened);
    let mut floating = float_window_tab(opened, 1);
    floating.update(|window, _| window.activate_window());
    floating.run_until_parked();
    let seat = opened
        .shell
        .read_with(&opened.window, |shell, _| shell.state.seat());
    assert_ne!(seat, Seat::Main, "that window is in use");
}

fn beside_the_agents_floating_chat(opened: &mut Opened) {
    in_another_chat(opened);
    float_window_tab(opened, 0);
    opened.window.update(|window, _| window.activate_window());
    opened.window.run_until_parked();
}

fn in_a_terminal(opened: &mut Opened) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.new_terminal(window, cx);
    });
    opened.window.run_until_parked();
}

fn with_a_page_of_theirs(opened: &mut Opened) -> PaneId {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.open_spec(PaneSpec::agent_browser("b90", "t1", Some(SECOND)), cx);
    });
    opened.window.run_until_parked();
    hears(opened, [PageEvent::Pressed]);
    focused(opened).expect("their page")
}

fn focused(opened: &Opened) -> Option<PaneId> {
    let shown = |shell: &ShellView, _: &gpui::App| {
        let tab = shell.state.showing()?;
        tab.focused().cloned()
    };
    opened.shell.read_with(&opened.window, shown)
}

fn in_an_address_bar(opened: &mut Opened) {
    let browser = with_a_page_of_theirs(opened);
    press_address_bar(opened, &browser);
}

fn on_the_strip(opened: &mut Opened) {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.state.keyboard.keep_in_shell();
        shell.sync(cx);
    });
    opened.window.run_until_parked();
}

fn in_a_panel(opened: &mut Opened) {
    let pane = open_panel(opened);
    let shell = opened.shell.clone();
    let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_ipc(panehost::IpcMessage { pane, text }, window, cx);
    });
    opened.window.run_until_parked();
}

fn renaming(opened: &mut Opened) {
    let (shell, pane) = (opened.shell.clone(), opened.pane.clone());
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.ask_rename((&pane, "Chat"), window, cx);
    });
    opened.window.run_until_parked();
}

fn composing_a_new_thread(opened: &mut Opened) {
    run(opened, ShellCommand::NewTab);
    let composing = in_modal(opened).expect("the composer");
    register(opened, &composing);
}

fn on_the_empty_strip(opened: &mut Opened) {
    run(opened, ShellCommand::NewTerminal);
    run(opened, ShellCommand::NewChat);
}

fn in_the_settings(opened: &mut Opened) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.show_settings(window, cx);
    });
    opened.window.run_until_parked();
}

fn with_a_menu_open(opened: &mut Opened) {
    summon(opened, Summon::SpaceButton);
    click_on(opened, "overview-new");
    click_on(opened, "space-draft-icon");
    assert_ne!(covered(&mut opened.window), (false, Vec::new()));
}

fn pointing_beside_another_chat(opened: &mut Opened) {
    let (pane, shell) = (opened.pane.clone(), opened.shell.clone());
    let layout = shell.read_with(&opened.window, |shell, _| shell.layout.clone());
    let tab = layout.read_with(&opened.window, |view, _| view.shown_tab());
    let placement = Placement {
        target: pane.clone(),
        edge: Edge::Right,
    };
    let beside = LayoutEvent::OpenChat {
        chat: "t2".into(),
        tab: tab.expect("a tab"),
        placement,
    };
    layout.update(&mut opened.window, |_, cx| cx.emit(beside));
    opened.window.run_until_parked();
    layout.update(&mut opened.window, |view, cx| view.page_entered(&pane, cx));
    opened.window.run_until_parked();
    assert_ne!(holes(opened), [], "the pointer shows the handle");
}

pub(crate) type User = (&'static str, fn(&mut Opened));

pub(crate) const USERS: [User; 18] = [
    ("in the same chat with its editor shut", |_| {}),
    ("in the same chat beside an editor tab", beside_an_editor),
    ("in another chat in another window tab", in_another_chat),
    ("in a chat floating in a window", in_a_floating_chat),
    (
        "in a chat while the agent's floats",
        beside_the_agents_floating_chat,
    ),
    ("in an editor tab of the same strip", with_an_editor),
    ("in a terminal of the same strip", in_a_terminal),
    ("in a page of their own", |opened| {
        with_a_page_of_theirs(opened);
    }),
    ("in the address bar of a page", in_an_address_bar),
    ("in the sidebar's search", |opened| {
        summon(opened, Summon::SearchKey);
    }),
    ("on a strip, with no field in use", on_the_strip),
    ("in a sidebar panel's page", in_a_panel),
    ("in a rename field", renaming),
    ("in the composer of a new thread", composing_a_new_thread),
    ("on the menu of a strip", on_the_empty_strip),
    ("in the settings", in_the_settings),
    ("with a menu open", with_a_menu_open),
    (
        "pointing at a chat beside another",
        pointing_beside_another_chat,
    ),
];
