use gpui::{Bounds, FocusHandle, Pixels};
use layout::{Tab, TabId};
use panehost::Keyboard;
use protocol::PaneId;
use webview::Call;

use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::Opened;

type Hole = (webview::Id, webview::Bounds);

#[derive(Debug, PartialEq)]
struct Screen {
    field: Option<FocusHandle>,
    covered: (bool, Vec<Bounds<Pixels>>),
    holes: Vec<Hole>,
}

#[derive(Debug, PartialEq)]
pub(crate) struct Strip {
    tab: TabId,
    focused: Option<PaneId>,
    selected: Option<PaneId>,
    shown: Option<PaneId>,
    open: bool,
}

#[derive(Debug, PartialEq)]
pub(crate) struct Spot {
    window_tab: Option<TabId>,
    strips: Vec<Strip>,
    keys: Keyboard,
    seat: Seat,
    screen: Screen,
}

fn strip_of(
    tab: &Tab,
    agents: Option<&PaneId>,
) -> Option<Strip> {
    let top = tab.pane_ids().into_iter().next()?;
    let group = tab.group_of(&top)?;
    let theirs = |pane: &&PaneId| Some(*pane) != agents;
    Some(Strip {
        tab: tab.id(),
        focused: tab.focused().cloned(),
        selected: group.active_tab().filter(theirs).cloned(),
        shown: group.shown().cloned(),
        open: group.editor_open(),
    })
}

pub(crate) fn holes(opened: &Opened) -> Vec<Hole> {
    let live = opened.mock.live_views();
    let calls = opened.mock.calls();
    let hole_of = |view: webview::Id| {
        let last = calls.iter().rev().find_map(|call| match call {
            Call::SetCutout { id, hole } if *id == view => Some(*hole),
            _ => None,
        });
        Some((view, last.flatten()?))
    };
    live.into_iter().filter_map(hole_of).collect()
}

pub(crate) fn spot(
    opened: &mut Opened,
    agents: Option<&PaneId>,
) -> Spot {
    let screen = Screen {
        field: opened.window.update(|window, cx| window.focused(cx)),
        covered: ui::testing::covered(&mut opened.window),
        holes: holes(opened),
    };
    let read = |shell: &ShellView, _: &gpui::App| seen(&shell.state, screen, agents);
    opened.shell.read_with(&opened.window, read)
}

fn seen(
    state: &ShellState,
    screen: Screen,
    agents: Option<&PaneId>,
) -> Spot {
    let tabs = state.layout().tabs().iter();
    Spot {
        window_tab: state.showing().map(Tab::id),
        strips: tabs.filter_map(|tab| strip_of(tab, agents)).collect(),
        keys: state.keyboard.held(),
        seat: state.seat(),
        screen,
    }
}
