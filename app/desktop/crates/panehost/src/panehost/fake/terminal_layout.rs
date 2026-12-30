use layout::{Command, Layout, PaneInstance, SpaceId, TERMINAL, THREAD_ID, TabId};
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::Result;
use crate::panehost::fake::host_chat;

pub fn terminal_layout(chat: Option<&str>) -> Result<Layout> {
    let mut layout = Layout::default();
    let tab = TabId(1);
    layout.apply(Command::AddTab {
        id: tab,
        title: String::new(),
        space: SpaceId::default(),
    })?;
    host_chat(&mut layout, tab, chat)?;
    let params = chat.map_or_else(
        || Ok(Params::default()),
        |chat| Params::default().with(THREAD_ID, chat),
    )?;
    let instance = PaneInstance {
        pane_id: PaneId::new("t1")?,
        type_id: PaneTypeId::new(TERMINAL)?,
        params,
        state: PaneState::default(),
    };
    layout.apply(Command::OpenPane {
        tab,
        instance,
        placement: None,
    })?;
    Ok(layout)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_terminal_belongs_to_the_chat_it_was_opened_for() {
        for chat in [None, Some("c1")] {
            let layout = terminal_layout(chat).unwrap();
            let terminal = layout.pane(&PaneId::new("t1").unwrap()).unwrap();
            assert_eq!(terminal.params.get(THREAD_ID), chat);
        }
    }
}
