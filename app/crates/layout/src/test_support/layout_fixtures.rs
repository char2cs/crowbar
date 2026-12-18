use protocol::{PaneState, PaneTypeId, Params};

use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::layout::tab::pane_instance::PaneInstance;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::placement::Placement;
use crate::test_support::tab_fixtures::id;

pub(crate) fn instance(name: &str) -> PaneInstance {
    PaneInstance {
        pane_id: id(name),
        type_id: PaneTypeId::new("core.terminal").unwrap(),
        params: Params::default(),
        state: PaneState::default(),
    }
}

pub(crate) fn chat(
    name: &str,
    chat_id: &str,
) -> PaneInstance {
    PaneInstance {
        type_id: PaneTypeId::new("core.chat").unwrap(),
        params: Params::default().with("chatId", chat_id).unwrap(),
        ..instance(name)
    }
}

pub(crate) fn open(
    tab: u64,
    instance: PaneInstance,
) -> Command {
    Command::OpenPane {
        tab: TabId(tab),
        instance,
        placement: None,
    }
}

pub(crate) fn add(tab: u64) -> Command {
    Command::AddTab {
        id: TabId(tab),
        title: format!("tab {tab}"),
        space: crate::SpaceId::default(),
    }
}

pub(crate) fn layout(commands: Vec<Command>) -> Layout {
    let mut layout = Layout::default();
    for command in commands {
        layout.apply(command).unwrap();
    }
    layout.validate().unwrap();
    layout
}

pub(crate) fn move_onto_itself(name: &str) -> Command {
    let placement = Placement {
        target: id(name),
        edge: Edge::Left,
    };
    Command::MovePane {
        pane: id(name),
        placement,
    }
}

pub(crate) fn sample() -> Layout {
    layout(vec![
        add(1),
        open(1, chat("a", "c1")),
        open(1, instance("b")),
        add(2),
        open(2, chat("c", "c2")),
    ])
}

pub(crate) fn stacked(names: &[&str]) -> Layout {
    let mut commands = vec![add(1), open(1, chat("chat", "stack"))];
    commands.extend(names.iter().map(|name| Command::OpenPaneInGroup {
        instance: instance(name),
        onto: id("chat"),
        index: None,
    }));
    layout(commands)
}

pub(crate) fn strip(layout: &Layout) -> String {
    let tab = layout.tab(TabId(1)).unwrap();
    let group = tab.group_of(&tab.pane_ids()[0]).unwrap();
    let written: Vec<String> = group
        .tabs()
        .iter()
        .map(|pane| {
            let pinned = group.is_pinned(pane).then(|| format!("[{pane}]"));
            pinned.unwrap_or_else(|| pane.to_string())
        })
        .collect();
    written.join(" ")
}
