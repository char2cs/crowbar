use layout::{Command, Layout, PaneInstance, TabId};
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::panes::surface::kinds::core::core_panes::TERMINAL;
use crate::system::test_support::host_chat;

pub(crate) fn terminal_layout(chat: Option<&str>) -> Layout {
    let mut layout = Layout::default();
    let tab = TabId(1);
    let add = Command::AddTab {
        id: tab,
        title: String::new(),
        space: layout::SpaceId::default(),
    };
    layout.apply(add).unwrap();
    host_chat(&mut layout, tab, chat);
    let params = chat.map_or_else(Params::default, |chat| {
        Params::default().with("threadId", chat).unwrap()
    });
    let instance = PaneInstance {
        pane_id: PaneId::new("t1").unwrap(),
        type_id: PaneTypeId::new(TERMINAL).unwrap(),
        params,
        state: PaneState::default(),
    };
    let placement = None;
    let open = Command::OpenPane {
        tab,
        instance,
        placement,
    };
    layout.apply(open).unwrap();
    layout
}
