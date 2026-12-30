use layout::{Command, Edge, EditorView, Half, PaneInstance, SpaceId};
use proptest::prelude::*;
use protocol::{PaneState, PaneTypeId, Params};
use serde_json::json;

use crate::fixture::{Fixture, Kind, SCREEN, add_tab, instance, open, pane_id, placement, tab_id};

const TABS: u8 = 4;
const PANES: u8 = 8;
const CHATS: u8 = 3;
const PAGES: u8 = 2;

#[derive(Debug, Clone)]
pub(crate) enum Step {
    AddTab(u8),
    CloseTab(u8),
    Activate(u8),
    MoveTab(u8, u8),
    Rename(u8),
    Open {
        tab: u8,
        pane: u8,
        kind: Kind,
        placement: Option<(u8, Edge)>,
    },
    OpenInGroup {
        pane: u8,
        kind: Kind,
        onto: u8,
        index: Option<u8>,
    },
    OpenPage(u8, u8),
    Reorder(u8, u8),
    Close(u8),
    Fix(u8),
    Unfix(u8),
    Focus(u8),
    MovePane(u8, u8, Edge),
    MoveToTab(u8, u8, Option<(u8, Edge)>),
    Detach(u8, u8),
    Swap(u8, u8),
    Resize(Vec<Half>, f32),
    Reset(Vec<Half>),
    SetState(u8, u8),
    ShowIdeMenu(u8),
    PlaceIde(u8, Edge, EditorView),
    Compose(u8, Kind),
    Discard(u8),
    OpenComposed(u8, u8),
}

fn edge() -> impl Strategy<Value = Edge> {
    prop_oneof![
        Just(Edge::Left),
        Just(Edge::Right),
        Just(Edge::Top),
        Just(Edge::Bottom)
    ]
}

fn stored_view() -> impl Strategy<Value = EditorView> {
    prop_oneof![Just(EditorView::Closed), Just(EditorView::Open)]
}

fn half() -> impl Strategy<Value = Half> {
    prop_oneof![Just(Half::First), Just(Half::Second)]
}

fn kind() -> impl Strategy<Value = Kind> {
    prop_oneof![
        3 => (0..CHATS).prop_map(Kind::Chat),
        3 => Just(Kind::Terminal),
        1 => Just(Kind::Settings),
    ]
}

fn step() -> impl Strategy<Value = Step> {
    let tab = 0..TABS;
    let pane = 0..PANES;
    prop_oneof![
        2 => tab.clone().prop_map(Step::AddTab),
        2 => tab.clone().prop_map(Step::CloseTab),
        1 => tab.clone().prop_map(Step::Activate),
        1 => (tab.clone(), 0..TABS).prop_map(|(t, i)| Step::MoveTab(t, i)),
        1 => tab.clone().prop_map(Step::Rename),
        6 => (tab.clone(), pane.clone(), kind(), proptest::option::of((0..PANES, edge())))
            .prop_map(|(tab, pane, kind, placement)| Step::Open { tab, pane, kind, placement }),
        5 => (pane.clone(), kind(), 0..PANES, proptest::option::of(0..4_u8))
            .prop_map(|(pane, kind, onto, index)| Step::OpenInGroup { pane, kind, onto, index }),
        4 => (pane.clone(), 0..4_u8).prop_map(|(p, index)| Step::Reorder(p, index)),
        3 => pane.clone().prop_map(Step::Close),
        4 => pane.clone().prop_map(Step::Fix),
        1 => pane.clone().prop_map(Step::Unfix),
        1 => pane.clone().prop_map(Step::Focus),
        2 => (pane.clone(), 0..PANES, edge()).prop_map(|(p, t, e)| Step::MovePane(p, t, e)),
        2 => (pane.clone(), tab.clone(), proptest::option::of((0..PANES, edge()))).prop_map(|(p, t, pl)| Step::MoveToTab(p, t, pl)),
        2 => (pane.clone(), tab.clone()).prop_map(|(p, t)| Step::Detach(p, t)),
        1 => (pane.clone(), 0..PANES).prop_map(|(a, b)| Step::Swap(a, b)),
        1 => (proptest::collection::vec(half(), 0..3), -100.0_f32..2200.0).prop_map(|(p, e)| Step::Resize(p, e)),
        1 => proptest::collection::vec(half(), 0..3).prop_map(Step::Reset),
        1 => (pane.clone(), 0..8_u8).prop_map(|(p, s)| Step::SetState(p, s)),
        2 => pane.clone().prop_map(Step::ShowIdeMenu),
        2 => (pane.clone(), edge(), stored_view()).prop_map(|(p, e, v)| Step::PlaceIde(p, e, v)),
        3 => (pane.clone(), kind()).prop_map(|(p, k)| Step::Compose(p, k)),
        1 => pane.clone().prop_map(Step::Discard),
        2 => (pane, tab).prop_map(|(p, t)| Step::OpenComposed(p, t)),
    ]
}

pub(crate) fn sequence() -> impl Strategy<Value = Vec<Step>> {
    proptest::collection::vec(step(), 1..60)
}

#[derive(Debug, Clone)]
pub(crate) enum Move {
    Apply(Step),
    Undo,
    Redo,
    Withdraw(u8),
}

fn beside_the_first_chat() -> impl Strategy<Value = Step> {
    let pane = 1..PANES;
    prop_oneof![
        4 => (pane.clone(), 0..PAGES).prop_map(|(pane, page)| Step::OpenPage(pane, page)),
        3 => pane.clone().prop_map(Step::Close),
        3 => pane.clone().prop_map(Step::Fix),
        1 => pane.prop_map(Step::Unfix),
    ]
}

#[derive(Debug, Clone)]
pub(crate) struct Session {
    pub(crate) room: Option<usize>,
    pub(crate) moves: Vec<Move>,
}

pub(crate) fn session() -> impl Strategy<Value = Session> {
    let room = proptest::option::of(0..6_usize);
    (room, moves()).prop_map(|(room, moves)| Session { room, moves })
}

fn moves() -> impl Strategy<Value = Vec<Move>> {
    let one = prop_oneof![
        8 => beside_the_first_chat().prop_map(Move::Apply),
        3 => step().prop_map(Move::Apply),
        6 => Just(Move::Undo),
        2 => Just(Move::Redo),
        1 => (0..PANES).prop_map(Move::Withdraw),
    ];
    proptest::collection::vec(one, 1..80)
}

pub(crate) fn command(step: &Step) -> Fixture<Command> {
    match tab_command(step) {
        Some(command) => Ok(command),
        None => pane_command(step),
    }
}

fn tab_command(step: &Step) -> Option<Command> {
    let command = match step.clone() {
        Step::AddTab(t) => add_tab(t),
        Step::CloseTab(t) => Command::CloseTab { tab: tab_id(t) },
        Step::Activate(t) => Command::ActivateTab { tab: tab_id(t) },
        Step::MoveTab(t, i) => Command::MoveTab {
            tab: tab_id(t),
            to_index: usize::from(i),
        },
        Step::Rename(t) => Command::RenameTab {
            tab: tab_id(t),
            title: format!("renamed {t}"),
        },
        Step::Resize(path, extent) => Command::ResizeSplit {
            tab: tab_id(0),
            path,
            bounds: SCREEN,
            first_extent: extent,
        },
        Step::Reset(path) => Command::ResetSplit {
            tab: tab_id(0),
            path,
        },
        _ => return None,
    };
    Some(command)
}

fn composer_command(step: &Step) -> Fixture<Option<Command>> {
    let command = match step.clone() {
        Step::Compose(pane, kind) => Command::Compose {
            space: SpaceId::default(),
            instance: instance(pane, kind)?,
        },
        Step::Discard(p) => Command::Discard { pane: pane_id(p)? },
        Step::OpenComposed(p, t) => Command::OpenComposed {
            pane: pane_id(p)?,
            tab: tab_id(t),
            floating: false,
        },
        _ => return Ok(None),
    };
    Ok(Some(command))
}

fn page_instance(
    pane: u8,
    page: u8,
) -> Fixture<PaneInstance> {
    Ok(PaneInstance {
        type_id: PaneTypeId::new("ext.sample.page")?,
        params: Params::default().with("threadId", format!("t{page}"))?,
        ..instance(pane, Kind::Terminal)?
    })
}

fn group_command(step: &Step) -> Fixture<Option<Command>> {
    let command = match step.clone() {
        Step::Open {
            tab,
            pane,
            kind,
            placement: at,
        } => open(tab, pane, kind, at)?,
        Step::OpenInGroup {
            pane,
            kind,
            onto,
            index,
        } => Command::OpenPaneInGroup {
            instance: instance(pane, kind)?,
            onto: pane_id(onto)?,
            index: index.map(usize::from),
        },
        Step::OpenPage(pane, page) => Command::OpenPaneInGroup {
            instance: page_instance(pane, page)?,
            onto: pane_id(0)?,
            index: None,
        },
        Step::Reorder(p, index) => Command::ReorderPane {
            pane: pane_id(p)?,
            index: usize::from(index),
        },
        _ => return Ok(None),
    };
    Ok(Some(command))
}

fn pane_command(step: &Step) -> Fixture<Command> {
    let grouped = group_command(step)?;
    match grouped.map_or_else(|| composer_command(step), |found| Ok(Some(found)))? {
        Some(command) => Ok(command),
        None => plain_pane_command(step),
    }
}

fn plain_pane_command(step: &Step) -> Fixture<Command> {
    let command = match step.clone() {
        Step::Close(p) => Command::ClosePane { pane: pane_id(p)? },
        Step::Fix(p) => Command::FixPane { pane: pane_id(p)? },
        Step::Unfix(p) => Command::UnfixPane { pane: pane_id(p)? },
        Step::Focus(p) => Command::FocusPane { pane: pane_id(p)? },
        Step::MovePane(p, t, e) => Command::MovePane {
            pane: pane_id(p)?,
            placement: placement((t, e))?,
        },
        Step::MoveToTab(p, t, at) => Command::MovePaneToTab {
            pane: pane_id(p)?,
            to: tab_id(t),
            placement: at.map(placement).transpose()?,
        },
        Step::Detach(p, t) => Command::DetachPane {
            pane: pane_id(p)?,
            new_tab: tab_id(t),
            title: "detached".into(),
        },
        Step::Swap(a, b) => Command::SwapPanes {
            a: pane_id(a)?,
            b: pane_id(b)?,
        },
        Step::SetState(p, s) => Command::SetPaneState {
            pane: pane_id(p)?,
            state: PaneState::new(json!({ "s": s }))?,
        },
        Step::ShowIdeMenu(p) => Command::ShowIdeMenu { pane: pane_id(p)? },
        Step::PlaceIde(p, edge, view) => Command::PlaceIde {
            pane: pane_id(p)?,
            edge,
            view,
        },
        other => unreachable!("{other:?} is a tab step"),
    };
    Ok(command)
}
