use layout::{Command, Layout, PaneInstance, TabId};
use protocol::{PaneId, PaneState, Params};

use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};

pub(crate) fn host_chat(
    layout: &mut Layout,
    tab: TabId,
    thread: Option<&str>,
) {
    let kind = chat_type().unwrap();
    let params = thread.map_or_else(Params::default, |thread| chat_params(thread).unwrap());
    let open = thread.and_then(|_| layout.find_pane(&kind, &params));
    if let Some(pane) = open.map(|pane| pane.pane_id.clone()) {
        return layout.apply(Command::FocusPane { pane }).unwrap();
    }
    let instance = PaneInstance {
        pane_id: PaneId::new(format!("host-{}", thread.unwrap_or_default())).unwrap(),
        type_id: kind,
        params,
        state: PaneState::default(),
    };
    let open = Command::OpenPane {
        tab,
        instance,
        placement: None,
    };
    layout.apply(open).unwrap();
}
