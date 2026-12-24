#[path = "support/fixture.rs"]
mod fixture;

use std::collections::BTreeSet;

use layout::{Command, Edge, EditorView, Error, Layout, PaneGroup, SidebarSide, Tab, TabId};
use protocol::PaneId;
use serde_json::json;

use crate::fixture::{Fixture, Kind, SCREEN, add_tab, open, pane_id, panes, placement, tab_id};

fn open_terminal(pane: u8) -> Fixture<Command> {
    open(0, pane, Kind::Terminal, None)
}

fn chat_with_an_ide_tab() -> Fixture<Layout> {
    let mut layout = Layout::default();
    let chat = open(0, 1, Kind::Chat(1), None)?;
    for command in [add_tab(0), chat, open_terminal(2)?] {
        layout.apply(command)?;
    }
    Ok(layout)
}

#[test]
fn the_ide_menu_opens_in_the_chats_group_with_no_tab_selected() -> Fixture<()> {
    let mut layout = chat_with_an_ide_tab()?;
    layout.apply(Command::ShowIdeMenu { pane: pane_id(2)? })?;
    let tab = layout.tab(tab_id(0)).ok_or("tab 0")?;
    let group = tab.group_of(&pane_id(2)?).ok_or("the group of p2")?;
    assert_eq!(group.active_tab(), None, "no IDE tab is selected");
    assert!(group.shows_ide_menu(), "the menu shows");
    assert!(group.editor_open(), "the IDE is open");
    assert!(!group.chat_selected(), "a narrow pane shows the IDE");
    assert_eq!(group.tabs(), [pane_id(2)?], "the IDE tab stays");
    assert_eq!(tab.focused(), Some(&pane_id(1)?), "the chat holds focus");
    layout.validate()?;
    Ok(())
}

fn group_of_chat(layout: &Layout) -> Fixture<&PaneGroup> {
    let tab = layout.tab(tab_id(0)).ok_or("tab 0")?;
    Ok(tab.group_of(&pane_id(1)?).ok_or("the group of p1")?)
}

fn set_view(
    layout: &mut Layout,
    view: EditorView,
) -> Fixture<()> {
    let pane = pane_id(2)?;
    Ok(layout.apply(Command::SetEditorView { pane, view })?)
}

#[test]
fn showing_an_ide_tab_opens_the_ide() -> Fixture<()> {
    let shows = [
        (
            "focusing a hidden tab",
            Command::FocusPane { pane: pane_id(2)? },
        ),
        ("opening another tab", open_terminal(3)?),
    ];
    for (name, show) in shows {
        let mut layout = chat_with_an_ide_tab()?;
        set_view(&mut layout, EditorView::Closed)?;
        layout.apply(show)?;
        let group = group_of_chat(&layout)?;
        assert!(group.editor_open(), "{name}: the IDE opens");
        assert!(!group.chat_selected(), "{name}: the IDE is selected");
    }
    Ok(())
}

#[test]
fn closing_the_ide_returns_focus_to_the_chat() -> Fixture<()> {
    let mut layout = chat_with_an_ide_tab()?;
    set_view(&mut layout, EditorView::Closed)?;
    let group = group_of_chat(&layout)?;
    assert!(!group.editor_open(), "closed");
    assert!(group.chat_selected(), "the chat is selected");
    let focused = layout.tab(tab_id(0)).and_then(Tab::focused);
    assert_eq!(focused, Some(&pane_id(1)?), "the chat holds focus");
    layout.validate()?;
    Ok(())
}

#[test]
fn covering_the_chat_gives_the_ide_the_selection() -> Fixture<()> {
    let mut layout = chat_with_an_ide_tab()?;
    layout.apply(Command::FocusPane { pane: pane_id(1)? })?;
    set_view(&mut layout, EditorView::Cover)?;
    let group = group_of_chat(&layout)?;
    assert_eq!(EditorView::of(group), EditorView::Cover);
    assert!(!group.chat_selected(), "the IDE is selected");
    let focused = layout.tab(tab_id(0)).and_then(Tab::focused);
    assert_eq!(focused, Some(&pane_id(2)?), "its tab holds focus");
    layout.validate()?;
    Ok(())
}

#[test]
fn a_placed_edge_survives_store_and_load() -> Fixture<()> {
    let mut layout = chat_with_an_ide_tab()?;
    let before = String::from_utf8(layout::store(&layout, &[])?)?;
    assert!(!before.contains("ideEdge"), "unplaced: {before}");
    layout.apply(Command::PlaceIde {
        pane: pane_id(1)?,
        edge: Edge::Top,
        view: EditorView::Open,
    })?;
    let loaded = layout::load(&layout::store(&layout, &[])?)?;
    let group = group_of_chat(loaded.layout())?;
    let edge = group.ide_edge_in(SCREEN, SidebarSide::Left);
    assert_eq!(edge, Edge::Top);
    Ok(())
}

#[test]
fn an_old_document_loads_with_no_edge() -> Fixture<()> {
    let loaded = layout::load(V3_FIXTURE)?;
    let tabs = loaded.layout().tabs();
    let groups: Vec<&PaneGroup> = tabs
        .iter()
        .flat_map(|tab| tab.leaves(SCREEN))
        .map(|(_, group)| group)
        .collect();
    assert!(!groups.is_empty(), "the old document has groups");
    for group in groups {
        let defaults =
            [SidebarSide::Left, SidebarSide::Right].map(|side| group.ide_edge_in(SCREEN, side));
        assert_eq!(defaults, [Edge::Right, Edge::Left], "{group:?}");
    }
    Ok(())
}

#[test]
fn a_group_with_no_chat_has_no_ide_menu() -> Fixture<()> {
    let mut layout = Layout::default();
    for command in [add_tab(0), open(0, 2, Kind::Settings, None)?] {
        layout.apply(command)?;
    }
    let before = layout.clone();
    let refused = layout.apply(Command::ShowIdeMenu { pane: pane_id(2)? });
    assert_eq!(refused, Err(Error::NotAChat(pane_id(2)?)));
    assert_eq!(layout, before, "unchanged");
    Ok(())
}

fn two_chats_with_ide_tabs() -> Fixture<Layout> {
    let mut layout = chat_with_an_ide_tab()?;
    let second = open(0, 4, Kind::Chat(2), None)?;
    layout.apply(open_terminal(3)?)?;
    layout.apply(second)?;
    layout.apply(open_terminal(5)?)?;
    Ok(layout)
}

fn ide_tabs(
    layout: &Layout,
    member: u8,
) -> Fixture<Vec<PaneId>> {
    let id = pane_id(member)?;
    let tab = layout.tab(tab_id(0)).ok_or("tab 0")?;
    Ok(tab.group_of(&id).ok_or("a group")?.tabs().to_vec())
}

fn reorder(
    pane: u8,
    index: usize,
) -> Fixture<Command> {
    Ok(Command::ReorderPane {
        pane: pane_id(pane)?,
        index,
    })
}

#[test]
fn reordering_moves_a_tab_within_its_own_group_only() -> Fixture<()> {
    let mut layout = two_chats_with_ide_tabs()?;
    layout.apply(reorder(3, 0)?)?;
    assert_eq!(ide_tabs(&layout, 1)?, [pane_id(3)?, pane_id(2)?]);
    assert_eq!(ide_tabs(&layout, 4)?, [pane_id(5)?], "the other group");
    let focused = layout.tab(tab_id(0)).and_then(Tab::focused);
    assert_eq!(focused, Some(&pane_id(3)?), "the moved tab is shown");
    layout.validate()?;
    let refused = [
        (reorder(1, 0)?, Error::ChatIsNotATab(pane_id(1)?)),
        (reorder(5, 1)?, Error::IndexOutOfRange { index: 1, len: 0 }),
        (reorder(7, 0)?, Error::PaneNotFound(pane_id(7)?)),
    ];
    for (command, error) in refused {
        let before = layout.clone();
        assert_eq!(layout.apply(command), Err(error));
        assert_eq!(layout, before, "unchanged");
    }
    Ok(())
}

fn placed(
    pane: u8,
    kind: Kind,
    beside: u8,
) -> Fixture<Command> {
    open(0, pane, kind, Some((beside, Edge::Right)))
}

fn standing() -> Fixture<Layout> {
    let mut layout = chat_with_an_ide_tab()?;
    for command in [
        placed(3, Kind::Settings, 1)?,
        add_tab(1),
        open(1, 4, Kind::Chat(2), None)?,
        add_tab(2),
    ] {
        layout.apply(command)?;
    }
    Ok(layout)
}

fn order(
    layout: &Layout,
    tab: u8,
) -> Vec<PaneId> {
    layout.tab(tab_id(tab)).map_or_else(Vec::new, Tab::pane_ids)
}

fn ids(panes: &[u8]) -> Fixture<Vec<PaneId>> {
    panes.iter().map(|pane| pane_id(*pane)).collect()
}

fn standalone_attempts() -> Fixture<[(&'static str, Command); 5]> {
    Ok([
        (
            "a terminal alone in a new tab",
            open(2, 5, Kind::Terminal, None)?,
        ),
        (
            "a terminal placed beside a chat",
            placed(5, Kind::Terminal, 1)?,
        ),
        ("a terminal joining a Settings pane", open_terminal(5)?),
        (
            "moving an IDE tab",
            Command::MovePane {
                pane: pane_id(2)?,
                placement: placement((3, Edge::Right))?,
            },
        ),
        (
            "moving an IDE tab to another tab",
            Command::MovePaneToTab {
                pane: pane_id(2)?,
                to: tab_id(1),
                placement: Some(placement((4, Edge::Right))?),
            },
        ),
    ])
}

#[test]
fn only_chats_and_settings_stand_at_the_top_level() -> Fixture<()> {
    for (name, refused) in standalone_attempts()? {
        let mut layout = standing()?;
        let before = layout.clone();
        let result = layout.apply(refused);
        assert!(
            matches!(result, Err(Error::NotTopLevel(_))),
            "{name}: {result:?}"
        );
        assert_eq!(layout, before, "{name}: unchanged");
    }
    Ok(())
}

#[test]
fn closing_a_chat_takes_its_ide_tabs_with_it() -> Fixture<()> {
    let mut layout = standing()?;
    layout.apply(Command::ClosePane { pane: pane_id(1)? })?;
    assert_eq!(order(&layout, 0), ids(&[3])?, "Settings stays");
    layout.validate()?;
    Ok(())
}

#[test]
fn closed_by_names_everything_a_close_removes() -> Fixture<()> {
    let cases = [
        (Command::ClosePane { pane: pane_id(1)? }, ids(&[1, 2])?),
        (Command::ClosePane { pane: pane_id(2)? }, ids(&[2])?),
        (
            Command::ClosePanes {
                panes: ids(&[2, 1])?,
            },
            ids(&[2, 1])?,
        ),
        (Command::CloseTab { tab: tab_id(0) }, ids(&[1, 2, 3])?),
        (Command::FocusPane { pane: pane_id(1)? }, ids(&[])?),
        (Command::ClosePane { pane: pane_id(7)? }, ids(&[])?),
    ];
    for (closing, expected) in cases {
        let mut layout = standing()?;
        assert_eq!(layout.closed_by(&closing), expected, "{closing:?}");
        let was = panes(&layout);
        let left: BTreeSet<PaneId> = was
            .iter()
            .filter(|pane| !expected.contains(pane))
            .cloned()
            .collect();
        layout.apply(closing).ok();
        assert_eq!(panes(&layout), left, "the close removes exactly those");
    }
    Ok(())
}

fn move_settings(to: u8) -> Fixture<Command> {
    Ok(Command::MovePaneToTab {
        pane: pane_id(3)?,
        to: tab_id(to),
        placement: None,
    })
}

#[test]
fn settings_moves_detaches_and_closes_like_a_chat() -> Fixture<()> {
    let mut layout = standing()?;
    layout.apply(Command::MovePane {
        pane: pane_id(3)?,
        placement: placement((1, Edge::Left))?,
    })?;
    assert_eq!(order(&layout, 0), ids(&[3, 1, 2])?, "moved");
    layout.apply(Command::SwapPanes {
        a: pane_id(3)?,
        b: pane_id(1)?,
    })?;
    assert_eq!(order(&layout, 0), ids(&[1, 2, 3])?, "swapped as groups");
    layout.apply(move_settings(1)?)?;
    assert_eq!(order(&layout, 1), ids(&[4, 3])?, "moved to a tab");
    let detach = Command::DetachPane {
        pane: pane_id(3)?,
        new_tab: tab_id(3),
        title: "Settings".into(),
    };
    layout.apply(detach.clone())?;
    assert_eq!(order(&layout, 3), ids(&[3])?, "detached");
    let alone = layout.apply(Command::DetachPane {
        pane: pane_id(3)?,
        new_tab: tab_id(4),
        title: "Again".into(),
    });
    assert_eq!(alone, Err(Error::OnlyPane(pane_id(3)?)), "already alone");
    layout.apply(Command::ClosePane { pane: pane_id(3)? })?;
    assert!(layout.tab(tab_id(3)).is_none(), "closed with its tab");
    layout.validate()?;
    Ok(())
}

const V3_FIXTURE: &[u8] = include_bytes!("fixtures/layout-v3.json");

#[test]
fn a_saved_standalone_pane_is_dropped_on_load() -> Fixture<()> {
    let restored = layout::load(V3_FIXTURE)?;
    let layout = restored.layout();
    assert!(layout.pane(&PaneId::new("pane-4")?).is_none(), "terminal");
    assert!(layout.pane(&PaneId::new("pane-1")?).is_some(), "chat");
    assert!(layout.pane(&PaneId::new("pane-2")?).is_some(), "its tab");
    layout.validate()?;
    Ok(())
}

#[test]
fn a_tab_emptied_by_the_drop_takes_its_shown_entry_with_it() -> Fixture<()> {
    let mut document: serde_json::Value = serde_json::from_slice(V3_FIXTURE)?;
    document["active"] = json!(3);
    let (layout, dropped) = layout::load(&serde_json::to_vec(&document)?)?.into_parts();
    assert!(dropped.iter().any(|pane| pane.pane_id.as_str() == "pane-7"));
    assert!(layout.tab(TabId(3)).is_none(), "the browser tab is gone");
    assert_eq!(serde_json::to_value(&layout)?["shown"], json!({}));
    layout.validate()?;
    Ok(())
}
