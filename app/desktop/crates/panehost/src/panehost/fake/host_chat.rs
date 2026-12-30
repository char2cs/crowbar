use layout::{Command, Layout, PaneInstance, TabId};
use protocol::{PaneId, PaneState, Params};

use crate::Result;
use crate::panehost::core::core_panes::{chat_params, chat_type};

pub fn host_chat(
    layout: &mut Layout,
    tab: TabId,
    thread: Option<&str>,
) -> Result<()> {
    let kind = chat_type()?;
    let params = thread.map_or_else(|| Ok(Params::default()), chat_params)?;
    let open = thread.and_then(|_| layout.find_pane(&kind, &params));
    if let Some(pane) = open.map(|pane| pane.pane_id.clone()) {
        layout.apply(Command::FocusPane { pane })?;
        return Ok(());
    }
    let instance = PaneInstance {
        pane_id: PaneId::new(format!("host-{}", thread.unwrap_or_default()))?,
        type_id: kind,
        params,
        state: PaneState::default(),
    };
    layout.apply(Command::OpenPane {
        tab,
        instance,
        placement: None,
    })?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use layout::SpaceId;

    use super::*;

    #[test]
    fn a_thread_s_chat_is_opened_once() {
        let mut layout = Layout::default();
        let tab = TabId(1);
        layout
            .apply(Command::AddTab {
                id: tab,
                title: String::new(),
                space: SpaceId::default(),
            })
            .unwrap();
        host_chat(&mut layout, tab, Some("c1")).unwrap();
        host_chat(&mut layout, tab, Some("c1")).unwrap();
        assert_eq!(layout.tabs()[0].pane_ids().len(), 1);
        host_chat(&mut layout, tab, None).unwrap();
        assert_eq!(layout.tabs()[0].pane_ids().len(), 2);
    }
}
