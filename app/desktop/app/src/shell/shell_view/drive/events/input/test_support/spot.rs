use gpui::FocusHandle;
use layout::{Tab, TabId};
use panehost::Keyboard;
use protocol::PaneId;

use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::Opened;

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
    field: Option<FocusHandle>,
    seat: Seat,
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

pub(crate) fn spot(
    opened: &mut Opened,
    agents: Option<&PaneId>,
) -> Spot {
    let field = opened.window.update(|window, cx| window.focused(cx));
    let read = |shell: &ShellView, _: &gpui::App| seen(&shell.state, (field, agents));
    opened.shell.read_with(&opened.window, read)
}

fn seen(
    state: &ShellState,
    (field, agents): (Option<FocusHandle>, Option<&PaneId>),
) -> Spot {
    let tabs = state.layout().tabs().iter();
    Spot {
        window_tab: state.showing().map(Tab::id),
        strips: tabs.filter_map(|tab| strip_of(tab, agents)).collect(),
        keys: state.keyboard.held(),
        field,
        seat: state.seat(),
    }
}
