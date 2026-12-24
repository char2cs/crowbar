use std::collections::BTreeSet;

use layout::{Command, Edge, Layout, PaneInstance, Placement, Rect, SpaceId, Tab, TabId};
use protocol::{PaneId, PaneState, PaneTypeId, Params};

pub(crate) const SCREEN: Rect = Rect {
    x: 0.0,
    y: 0.0,
    width: 2000.0,
    height: 1000.0,
};

pub(crate) type Fixture<T> = Result<T, Box<dyn std::error::Error>>;

#[derive(Debug, Clone, Copy)]
pub(crate) enum Kind {
    Chat(u8),
    Terminal,
    Settings,
}

pub(crate) fn pane_id(n: u8) -> Fixture<PaneId> {
    Ok(PaneId::new(format!("p{n}"))?)
}

pub(crate) fn tab_id(n: u8) -> TabId {
    TabId(u64::from(n))
}

pub(crate) fn placement((target, edge): (u8, Edge)) -> Fixture<Placement> {
    Ok(Placement {
        target: pane_id(target)?,
        edge,
    })
}

pub(crate) fn instance(
    pane: u8,
    kind: Kind,
) -> Fixture<PaneInstance> {
    let (type_id, params) = match kind {
        Kind::Chat(chat) => (
            PaneTypeId::CHAT,
            Params::default().with("chatId", format!("c{chat}"))?,
        ),
        Kind::Terminal => ("core.terminal", Params::default()),
        Kind::Settings => (PaneTypeId::SETTINGS, Params::default()),
    };
    Ok(PaneInstance {
        pane_id: pane_id(pane)?,
        type_id: PaneTypeId::new(type_id)?,
        params,
        state: PaneState::default(),
    })
}

pub(crate) fn add_tab(t: u8) -> Command {
    Command::AddTab {
        id: tab_id(t),
        title: format!("tab {t}"),
        space: SpaceId::default(),
    }
}

pub(crate) fn open(
    tab: u8,
    pane: u8,
    kind: Kind,
    at: Option<(u8, Edge)>,
) -> Fixture<Command> {
    Ok(Command::OpenPane {
        tab: tab_id(tab),
        instance: instance(pane, kind)?,
        placement: at.map(placement).transpose()?,
    })
}

pub(crate) fn panes(layout: &Layout) -> BTreeSet<PaneId> {
    layout.tabs().iter().flat_map(Tab::pane_ids).collect()
}
