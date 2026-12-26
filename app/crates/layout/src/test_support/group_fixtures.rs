use protocol::{PaneId, PaneTypeId, Params};

use crate::error::Error;
use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;
use crate::layout::tree::placement::Placement;
use crate::test_support::tab_fixtures::{editor, id};

pub(crate) const SCREEN: Rect = Rect {
    x: 0.0,
    y: 0.0,
    width: 3000.0,
    height: 1000.0,
};

pub(crate) fn apply(
    layout: &mut Layout,
    command: Command,
) {
    layout.apply(command).unwrap();
    layout.validate().unwrap();
}

pub(crate) fn open_cmd(
    instance: PaneInstance,
    seat: (&str, Option<usize>),
) -> Command {
    Command::OpenPaneInGroup {
        instance,
        onto: id(seat.0),
        index: seat.1,
    }
}

pub(crate) fn reorder_cmd(
    moved: &str,
    index: usize,
) -> Command {
    Command::ReorderPane {
        pane: id(moved),
        index,
    }
}

pub(crate) fn open_in(
    layout: &mut Layout,
    new: &str,
    seat: (&str, Option<usize>),
) {
    apply(layout, open_cmd(editor(new), seat));
}

pub(crate) fn stack(
    layout: &mut Layout,
    new: &str,
    onto: &str,
) {
    open_in(layout, new, (onto, None));
}

pub(crate) fn split(
    layout: &mut Layout,
    tab: u64,
    new: &str,
) {
    let placement = layout
        .tab(TabId(tab))
        .and_then(Tab::focused)
        .map(|target| Placement {
            target: target.clone(),
            edge: Edge::Right,
        });
    let command = Command::OpenPane {
        tab: TabId(tab),
        instance: chat(new),
        placement,
    };
    apply(layout, command);
}

pub(crate) fn chat(name: &str) -> PaneInstance {
    PaneInstance {
        type_id: PaneTypeId::new(PaneTypeId::CHAT).unwrap(),
        params: Params::default().with("chatId", name).unwrap(),
        ..editor(name)
    }
}

pub(crate) fn add_tab(
    layout: &mut Layout,
    tab: u64,
) {
    let command = Command::AddTab {
        id: TabId(tab),
        title: format!("tab {tab}"),
        space: crate::SpaceId::default(),
    };
    apply(layout, command);
}

pub(crate) fn focus(
    layout: &mut Layout,
    name: &str,
) {
    apply(layout, Command::FocusPane { pane: id(name) });
}

pub(crate) fn close(
    layout: &mut Layout,
    name: &str,
) {
    apply(layout, Command::ClosePane { pane: id(name) });
}

pub(crate) fn refuses(
    command: Command,
    error: &Error,
    name: &str,
) {
    let mut layout = fixture();
    let before = layout.clone();
    assert_eq!(layout.apply(command).as_ref(), Err(error), "{name}");
    assert_eq!(layout, before, "{name}: unchanged");
}

pub(crate) type Seeded = (u64, &'static str, &'static [&'static str]);

pub(crate) const GROUPS: [Seeded; 5] = [
    (1, "A", &["a", "b", "c"]),
    (1, "D", &["d"]),
    (1, "E", &["e", "f"]),
    (2, "X", &["x", "y"]),
    (3, "Z", &["z"]),
];

pub(crate) fn fixture() -> Layout {
    let mut layout = Layout::default();
    for tab in 1..=3 {
        add_tab(&mut layout, tab);
    }
    for group in GROUPS {
        seed(&mut layout, group);
    }
    focus(&mut layout, "c");
    layout
        .apply(Command::ActivateTab { tab: TabId(1) })
        .unwrap();
    layout
}

pub(crate) fn seed(
    layout: &mut Layout,
    (tab, chat, tabs): Seeded,
) {
    split(layout, tab, chat);
    for new in tabs {
        stack(layout, new, chat);
    }
}

pub(crate) fn marked(
    name: &PaneId,
    active: &PaneId,
) -> String {
    if name == active {
        return format!("{name}*");
    }
    name.to_string()
}

pub(crate) fn written(
    names: &[PaneId],
    active: &PaneId,
) -> String {
    let marked: Vec<String> = names.iter().map(|name| marked(name, active)).collect();
    marked.join(" ")
}

pub(crate) fn strips(
    layout: &Layout,
    tab: u64,
) -> Vec<String> {
    let tab = layout.tab(TabId(tab)).unwrap();
    tab.leaves(SCREEN)
        .iter()
        .filter_map(|(_, group)| Some(written(group.tabs(), group.shown()?)))
        .collect()
}

pub(crate) fn focused(layout: &Layout) -> String {
    layout
        .showing("")
        .and_then(|tab| tab.focused().map(ToString::to_string))
        .unwrap_or_default()
}

pub(crate) fn shown_tab(layout: &Layout) -> Option<TabId> {
    layout.showing("").map(Tab::id)
}
