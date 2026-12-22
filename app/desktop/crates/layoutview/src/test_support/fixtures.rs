use layout::{Command, Layout, PaneGroup, PaneInstance, Placement, Presentation, Rect, Tab, TabId};
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::geometry::chrome::chrome_context::ChromeContext;
use crate::geometry::pane_frame::PaneFrame;
use crate::host::pane::pane_hole::PaneHole;
use crate::host::pane::pane_source::PaneSource;
use crate::layout_view::swipe::laid_group::LaidGroup;
use crate::layoutview::holes_in;

pub(crate) fn pane_id(name: &str) -> PaneId {
    PaneId::new(name).expect("test pane ids are valid")
}

fn chat(name: &str) -> PaneInstance {
    PaneInstance {
        pane_id: pane_id(name),
        type_id: PaneTypeId::new("core.chat").expect("valid type"),
        params: Params::default().with("chat", name).expect("valid params"),
        state: PaneState::default(),
    }
}

pub(crate) fn editor(name: &str) -> PaneInstance {
    PaneInstance {
        type_id: PaneTypeId::new("core.terminal").expect("valid type"),
        ..chat(name)
    }
}

pub(crate) fn settings_layout() -> Layout {
    let mut layout = layout_of("a", &[]);
    let settings = PaneInstance {
        type_id: PaneTypeId::new("core.settings").expect("valid type"),
        ..chat("s")
    };
    let open = Command::OpenPane {
        tab: TabId(2),
        instance: settings,
        placement: None,
    };
    let tab = Command::AddTab {
        id: TabId(2),
        title: "Settings".into(),
        space: layout::SpaceId::default(),
    };
    for command in [tab, open] {
        layout.apply(command).expect("settings opened");
    }
    layout
}

pub(crate) fn layout_of(
    first: &str,
    others: &[(&str, &str, layout::Edge)],
) -> Layout {
    let mut layout = Layout::default();
    let tab = TabId(1);
    layout
        .apply(Command::AddTab {
            id: tab,
            title: "Tab".into(),
            space: layout::SpaceId::default(),
        })
        .expect("add tab");
    layout
        .apply(Command::OpenPane {
            tab,
            instance: chat(first),
            placement: None,
        })
        .expect("open first");
    for split in others {
        open_beside(&mut layout, tab, split);
    }
    layout
}

fn open_beside(
    layout: &mut Layout,
    tab: TabId,
    split: &(&str, &str, layout::Edge),
) {
    let (name, beside, edge) = split;
    let placement = Some(Placement {
        target: pane_id(beside),
        edge: *edge,
    });
    let command = Command::OpenPane {
        tab,
        instance: chat(name),
        placement,
    };
    layout.apply(command).expect("open pane");
}

pub(crate) fn open_tab(
    layout: &mut Layout,
    name: &str,
) {
    let open = Command::OpenPane {
        tab: TabId(1),
        instance: editor(name),
        placement: None,
    };
    layout.apply(open).expect("open a tab");
}

pub(crate) fn stacked_layout() -> Layout {
    let mut layout = layout_of("a", &[("host", "a", layout::Edge::Right)]);
    for name in ["b", "c"] {
        stack_onto(&mut layout, "host", name);
    }
    layout
}

fn stack_onto(
    layout: &mut Layout,
    chat: &str,
    name: &str,
) {
    let open = Command::OpenPaneInGroup {
        instance: editor(name),
        onto: pane_id(chat),
        index: None,
    };
    layout.apply(open).expect("stack");
}

pub(crate) fn strip_layout(shown: &str) -> Layout {
    let mut layout = layout_of("host", &[]);
    for name in ["a", "b", "c"] {
        stack_onto(&mut layout, "host", name);
    }
    let focus = Command::FocusPane {
        pane: pane_id(shown),
    };
    layout.apply(focus).expect("focus");
    layout
}

pub(crate) fn resting_holes(
    tab: &Tab,
    (content, chrome): (Rect, ChromeContext),
    source: &dyn PaneSource,
) -> Vec<PaneHole> {
    let resting = |group: &PaneGroup, frame: &PaneFrame| {
        LaidGroup::resting(Presentation::of(group, frame.local(), chrome.side))
    };
    holes_in(tab, (content, chrome), (source, &resting))
}
