use std::collections::{BTreeMap, BTreeSet};

use layout::{
    Branch, Command, Edge, EditorView, Error, Layout, LayoutHistory, PaneGroup, PaneInstance,
    Placement, Rect, SidebarSide, SpaceId, Tab, TabId,
};
use proptest::prelude::*;
use protocol::{PaneId, PaneState, PaneTypeId, Params};
use serde_json::json;

const TABS: u8 = 4;
const PANES: u8 = 8;
const CHATS: u8 = 3;
const SCREEN: Rect = Rect {
    x: 0.0,
    y: 0.0,
    width: 2000.0,
    height: 1000.0,
};

#[derive(Debug, Clone, Copy)]
enum Kind {
    Chat(u8),
    Terminal,
    Settings,
}

#[derive(Debug, Clone)]
enum Step {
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
    Reorder(u8, u8),
    Close(u8),
    Focus(u8),
    MovePane(u8, u8, Edge),
    MoveToTab(u8, u8, Option<(u8, Edge)>),
    Detach(u8, u8),
    Swap(u8, u8),
    Resize(Vec<Branch>, f32),
    Reset(Vec<Branch>),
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

fn branch() -> impl Strategy<Value = Branch> {
    prop_oneof![Just(Branch::First), Just(Branch::Second)]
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
        1 => pane.clone().prop_map(Step::Focus),
        2 => (pane.clone(), 0..PANES, edge()).prop_map(|(p, t, e)| Step::MovePane(p, t, e)),
        2 => (pane.clone(), tab.clone(), proptest::option::of((0..PANES, edge()))).prop_map(|(p, t, pl)| Step::MoveToTab(p, t, pl)),
        2 => (pane.clone(), tab.clone()).prop_map(|(p, t)| Step::Detach(p, t)),
        1 => (pane.clone(), 0..PANES).prop_map(|(a, b)| Step::Swap(a, b)),
        1 => (proptest::collection::vec(branch(), 0..3), -100.0_f32..2200.0).prop_map(|(p, e)| Step::Resize(p, e)),
        1 => proptest::collection::vec(branch(), 0..3).prop_map(Step::Reset),
        1 => (pane.clone(), 0..8_u8).prop_map(|(p, s)| Step::SetState(p, s)),
        2 => pane.clone().prop_map(Step::ShowIdeMenu),
        2 => (pane.clone(), edge(), stored_view()).prop_map(|(p, e, v)| Step::PlaceIde(p, e, v)),
        3 => (pane.clone(), kind()).prop_map(|(p, k)| Step::Compose(p, k)),
        1 => pane.clone().prop_map(Step::Discard),
        2 => (pane, tab).prop_map(|(p, t)| Step::OpenComposed(p, t)),
    ]
}

fn sequence() -> impl Strategy<Value = Vec<Step>> {
    proptest::collection::vec(step(), 1..60)
}

type Fixture<T> = Result<T, Box<dyn std::error::Error>>;

fn failed(error: &dyn std::error::Error) -> TestCaseError {
    TestCaseError::fail(error.to_string())
}

fn pane_id(n: u8) -> Fixture<PaneId> {
    Ok(PaneId::new(format!("p{n}"))?)
}

fn tab_id(n: u8) -> TabId {
    TabId(u64::from(n))
}

fn placement((target, edge): (u8, Edge)) -> Fixture<Placement> {
    Ok(Placement {
        target: pane_id(target)?,
        edge,
    })
}

fn instance(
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

fn command(step: &Step) -> Fixture<Command> {
    match tab_command(step) {
        Some(command) => Ok(command),
        None => pane_command(step),
    }
}

fn tab_command(step: &Step) -> Option<Command> {
    let command = match step.clone() {
        Step::AddTab(t) => Command::AddTab {
            id: tab_id(t),
            title: format!("tab {t}"),
            space: SpaceId::default(),
        },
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
        },
        _ => return Ok(None),
    };
    Ok(Some(command))
}

fn group_command(step: &Step) -> Fixture<Option<Command>> {
    let command = match step.clone() {
        Step::Open {
            tab,
            pane,
            kind,
            placement: at,
        } => Command::OpenPane {
            tab: tab_id(tab),
            instance: instance(pane, kind)?,
            placement: at.map(placement).transpose()?,
        },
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

fn panes(layout: &Layout) -> BTreeSet<PaneId> {
    layout.tabs().iter().flat_map(Tab::pane_ids).collect()
}

fn empty_tabs(layout: &Layout) -> BTreeSet<TabId> {
    layout
        .tabs()
        .iter()
        .filter(|t| t.is_empty())
        .map(Tab::id)
        .collect()
}

fn identities(layout: &Layout) -> BTreeMap<PaneId, (PaneTypeId, Params)> {
    panes(layout)
        .into_iter()
        .filter_map(|id| {
            layout
                .pane(&id)
                .map(|p| (id, (p.type_id.clone(), p.params.clone())))
        })
        .collect()
}

fn states(layout: &Layout) -> BTreeMap<PaneId, PaneState> {
    panes(layout)
        .into_iter()
        .filter_map(|id| layout.pane(&id).map(|p| (id, p.state.clone())))
        .collect()
}

fn gone_with(
    before: &Layout,
    closed: &PaneId,
) -> BTreeSet<PaneId> {
    let tab = before.tab_of(closed);
    let group = tab.and_then(|tab| tab.group_of(closed));
    let Some(group) = group.filter(|group| group.top() == Some(closed)) else {
        return BTreeSet::from([closed.clone()]);
    };
    group
        .chat()
        .into_iter()
        .chain(group.tabs())
        .cloned()
        .collect()
}

fn check_transition(
    step: &Step,
    before: &Layout,
    after: &Layout,
) -> Fixture<()> {
    let (was, now) = (panes(before), panes(after));
    match step {
        Step::Close(p) => {
            let gone = gone_with(before, &pane_id(*p)?);
            let expected: BTreeSet<_> = was.difference(&gone).cloned().collect();
            assert_eq!(now, expected, "{step:?}: exactly the closed panes are gone");
        },
        Step::CloseTab(t) => {
            let gone: BTreeSet<_> = before
                .tab(tab_id(*t))
                .map_or_else(BTreeSet::new, |tab| tab.pane_ids().into_iter().collect());
            let expected: BTreeSet<_> = was.difference(&gone).cloned().collect();
            assert_eq!(now, expected, "{step:?}: exactly the tab's panes are gone");
        },
        Step::Open { .. } | Step::OpenInGroup { .. } | Step::OpenComposed(..) => {
            assert!(
                was.is_subset(&now) && now.len() <= was.len() + 1,
                "{step:?}: opens at most one pane and loses none"
            );
        },
        _ => assert_eq!(now, was, "{step:?}: no pane appears or disappears"),
    }
    check_what_stayed(step, before, after);
    check_focus(step, after);
    Ok(())
}

fn check_what_stayed(
    step: &Step,
    before: &Layout,
    after: &Layout,
) {
    let mut allowed = empty_tabs(before);
    if let Step::AddTab(t) = step {
        allowed.insert(tab_id(*t));
    }
    assert!(
        empty_tabs(after).is_subset(&allowed),
        "{step:?}: a command left an empty tab behind"
    );
    let (old, new) = (identities(before), identities(after));
    for (id, identity) in &old {
        assert!(
            new.get(id).is_none_or(|n| n == identity),
            "{step:?}: {id} changed what it is"
        );
    }
    let (old_state, new_state) = (states(before), states(after));
    for (id, state) in &old_state {
        let touched =
            matches!(step, Step::SetState(p, _) if pane_id(*p).is_ok_and(|named| named == *id));
        assert!(
            touched || new_state.get(id).is_none_or(|n| n == state),
            "{step:?}: {id} lost its state"
        );
    }
}

fn check_focus(
    step: &Step,
    after: &Layout,
) {
    let shown = |pane: u8| {
        pane_id(pane).is_ok_and(|id| after.showing("").is_some_and(|t| t.focused() == Some(&id)))
    };
    let composing = |p: u8| pane_id(p).is_ok_and(|id| after.tab_of(&id).is_none());
    match step {
        Step::Focus(p) if composing(*p) => {},
        Step::Focus(p) | Step::Detach(p, _) | Step::MoveToTab(p, _, _) | Step::Reorder(p, _) => {
            assert!(shown(*p), "{step:?}: the pane is shown and focused");
        },
        Step::ShowIdeMenu(p) => assert!(
            menu_beside_its_focused_chat(after, *p),
            "{step:?}: the menu shows beside its focused chat"
        ),
        _ => {},
    }
    for tab in after.tabs() {
        assert_eq!(
            tab.focused().is_some(),
            !tab.is_empty(),
            "{step:?}: focus iff panes"
        );
    }
}

fn menu_beside_its_focused_chat(
    layout: &Layout,
    pane: u8,
) -> bool {
    let Ok(id) = pane_id(pane) else {
        return false;
    };
    let tab = layout.showing("");
    tab.and_then(|tab| tab.group_of(&id).map(|group| (tab, group)))
        .is_some_and(|(tab, group)| tab.focused() == group.chat() && group.shows_ide_menu())
}

fn without_composers(layout: &Layout) -> Layout {
    let mut saved = layout.clone();
    for pane in layout.pane_ids().filter(|id| layout.tab_of(id).is_none()) {
        saved.apply(Command::Discard { pane }).ok();
    }
    saved
}

fn run(steps: &[Step]) -> Fixture<Layout> {
    let mut layout = Layout::default();
    for step in steps {
        let before = layout.clone();
        match layout.apply(command(step)?) {
            Ok(()) => check_transition(step, &before, &layout)?,
            Err(_) => assert_eq!(
                layout, before,
                "{step:?}: a refused command changed the layout"
            ),
        }
        let valid = layout.validate();
        assert!(valid.is_ok(), "{step:?}: {valid:?}");
    }
    Ok(layout)
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(256))]

    #[test]
    fn random_sequences_keep_every_invariant(steps in sequence()) {
        let layout = run(&steps).map_err(|error| failed(&*error))?;
        let json = serde_json::to_value(&layout).unwrap();
        let loaded: Layout = serde_json::from_value(json).unwrap();
        prop_assert_eq!(loaded, without_composers(&layout), "a valid layout survives a round trip through its stored form");
    }

    #[test]
    fn undoing_everything_empties_the_layout_and_redoing_restores_it(steps in sequence()) {
        let mut history = LayoutHistory::default();
        for step in &steps {
            history.apply(command(step).map_err(|error| failed(&*error))?).ok();
        }
        let last = history.layout().clone();
        while history.undo() {
            history.layout().validate().unwrap();
        }
        prop_assert_eq!(without_composers(history.layout()), Layout::default());
        while history.redo() {
            history.layout().validate().unwrap();
        }
        prop_assert_eq!(without_composers(history.layout()), without_composers(&last));
    }

    #[test]
    fn each_undo_returns_to_the_layout_before_that_step(steps in sequence()) {
        let structural: Vec<Step> = steps
            .into_iter()
            .filter(|s| !matches!(s, Step::Activate(_) | Step::Focus(_) | Step::Resize(..) | Step::Reset(_) | Step::SetState(..)))
            .collect();
        let mut history = LayoutHistory::default();
        let mut before_each = Vec::new();
        for step in &structural {
            let before = without_composers(history.layout());
            let command = command(step).map_err(|error| failed(&*error))?;
            let undoable = command.is_structural();
            let applied = history.apply(command).is_ok();
            let changed = without_composers(history.layout()) != before;
            before_each.extend((undoable && applied && changed).then_some(before));
        }
        for before in before_each.iter().rev() {
            prop_assert!(history.undo());
            prop_assert_eq!(&without_composers(history.layout()), before);
        }
    }

    #[test]
    fn panes_never_overlap_or_leave_the_screen(steps in sequence()) {
        let layout = run(&steps).map_err(|error| failed(&*error))?;
        for tab in layout.tabs() {
            let slots = tab.layout(SCREEN);
            prop_assert!(slots.iter().all(|slot| on_screen(slot.rect)), "a pane left the screen");
            prop_assert!(first_overlap(&slots).is_none(), "{:?}", first_overlap(&slots));
        }
    }
}

fn on_screen(r: Rect) -> bool {
    let inside_x = r.x >= -0.01 && r.x + r.width <= SCREEN.width + 0.01;
    let inside_y = r.y >= -0.01 && r.y + r.height <= SCREEN.height + 0.01;
    r.width >= 0.0 && r.height >= 0.0 && inside_x && inside_y
}

fn apart(
    a: Rect,
    b: Rect,
) -> bool {
    a.x + a.width <= b.x + 0.01
        || b.x + b.width <= a.x + 0.01
        || a.y + a.height <= b.y + 0.01
        || b.y + b.height <= a.y + 0.01
}

fn first_overlap(slots: &[layout::PaneSlot]) -> Option<String> {
    slots.iter().enumerate().find_map(|(i, a)| {
        slots
            .iter()
            .skip(i + 1)
            .find(|b| !apart(a.rect, b.rect))
            .map(|b| format!("{a:?} overlaps {b:?}"))
    })
}

fn type_into_pane(
    history: &mut LayoutHistory,
    keystroke: u32,
) -> Fixture<()> {
    let draft = "x".repeat(usize::try_from(keystroke % 512)?);
    let command = Command::SetPaneState {
        pane: pane_id(2)?,
        state: PaneState::new(json!({ "draft": draft }))?,
    };
    history.apply(command)?;
    Ok(())
}

#[test]
fn state_sent_per_keystroke_never_grows_history_or_copies_the_layout() -> Fixture<()> {
    let mut history = LayoutHistory::default();
    history.apply(command(&Step::AddTab(0))?)?;
    for pane in 0..4 {
        history.apply(command(&opening(0, pane, Kind::Chat(pane)))?)?;
    }
    for keystroke in 0..2000_u32 {
        type_into_pane(&mut history, keystroke)?;
    }
    let mut undone = 0;
    while history.undo() {
        undone += 1;
    }
    assert_eq!(undone, 5, "only the five structural commands are undoable");
    Ok(())
}

#[test]
fn commands_naming_nothing_that_exists_are_refused_and_change_nothing() -> Fixture<()> {
    let cases = [
        (
            "closing an unknown tab",
            Command::CloseTab { tab: tab_id(1) },
        ),
        (
            "activating an unknown tab",
            Command::ActivateTab { tab: tab_id(1) },
        ),
        (
            "closing an unknown pane",
            Command::ClosePane { pane: pane_id(1)? },
        ),
        (
            "focusing an unknown pane",
            Command::FocusPane { pane: pane_id(1)? },
        ),
    ];
    for (name, refused) in cases {
        let mut layout = Layout::default();
        assert!(layout.apply(refused).is_err(), "{name}");
        assert_eq!(layout, Layout::default(), "{name}");
    }
    Ok(())
}

fn open_step(pane: u8) -> Step {
    opening(0, pane, Kind::Terminal)
}

fn opening(
    tab: u8,
    pane: u8,
    kind: Kind,
) -> Step {
    Step::Open {
        tab,
        pane,
        kind,
        placement: None,
    }
}

fn add_in(
    tab: u8,
    space: &str,
) -> Command {
    Command::AddTab {
        id: tab_id(tab),
        title: format!("tab {tab}"),
        space: SpaceId::new(space),
    }
}

fn open_in(
    tab: u8,
    pane: u8,
) -> Fixture<Command> {
    command(&opening(tab, pane, Kind::Chat(pane)))
}

fn adopt(
    tab: u8,
    space: &str,
) -> Command {
    Command::AdoptSpace {
        tab: tab_id(tab),
        space: SpaceId::new(space),
    }
}

fn shown_in(
    layout: &Layout,
    space: &str,
) -> Option<TabId> {
    layout.showing(space).map(Tab::id)
}

fn two_spaces() -> Fixture<Layout> {
    let mut layout = Layout::default();
    for step in [
        add_in(1, "p1"),
        open_in(1, 1)?,
        add_in(2, "p2"),
        open_in(2, 2)?,
    ] {
        layout.apply(step)?;
    }
    Ok(layout)
}

#[test]
fn a_tab_shown_in_one_space_is_not_shown_in_another() -> Fixture<()> {
    let mut layout = two_spaces()?;
    assert_eq!(shown_in(&layout, "p1"), Some(tab_id(1)), "p1 shows its tab");
    assert_eq!(shown_in(&layout, "p2"), Some(tab_id(2)), "p2 shows its tab");
    assert_eq!(shown_in(&layout, "p3"), None, "p3 shows its stage");
    assert_eq!(
        layout.tab(tab_id(2)).map(Tab::space),
        Some("p2"),
        "made in p2"
    );
    layout.apply(Command::FocusPane { pane: pane_id(2)? })?;
    assert_eq!(
        shown_in(&layout, "p1"),
        Some(tab_id(1)),
        "focus stays in p2"
    );
    layout.apply(Command::CloseTab { tab: tab_id(1) })?;
    assert_eq!(shown_in(&layout, "p1"), None, "p1 falls back to its stage");
    assert_eq!(shown_in(&layout, "p2"), Some(tab_id(2)), "p2 untouched");
    layout.validate()?;
    Ok(())
}

#[test]
fn closing_a_shown_tab_hands_over_within_its_own_space() -> Fixture<()> {
    let mut layout = two_spaces()?;
    for step in [
        add_in(3, "p1"),
        open_in(3, 3)?,
        add_in(4, "p2"),
        open_in(4, 4)?,
    ] {
        layout.apply(step)?;
    }
    layout.apply(Command::CloseTab { tab: tab_id(3) })?;
    assert_eq!(shown_in(&layout, "p1"), Some(tab_id(1)), "p1's other tab");
    assert_eq!(shown_in(&layout, "p2"), Some(tab_id(4)), "p2 untouched");
    Ok(())
}

#[test]
fn withdrawing_an_open_restores_the_shown_tab_only_of_the_space_it_changed() -> Fixture<()> {
    let mut history = LayoutHistory::default();
    for step in [
        add_in(1, "p1"),
        open_in(1, 1)?,
        add_in(2, "p1"),
        open_in(2, 2)?,
        add_in(3, "p2"),
        open_in(3, 3)?,
        add_in(4, "p2"),
        open_in(4, 4)?,
        Command::ActivateTab { tab: tab_id(1) },
        open_in(2, 5)?,
    ] {
        history.apply(step)?;
    }
    history.apply(Command::ActivateTab { tab: tab_id(3) })?;
    history.withdraw(&pane_id(5)?)?;
    let layout = history.layout();
    assert_eq!(
        shown_in(layout, "p1"),
        Some(tab_id(1)),
        "p1 back where it was"
    );
    assert_eq!(
        shown_in(layout, "p2"),
        Some(tab_id(3)),
        "p2 keeps the later switch"
    );
    layout.validate()?;
    Ok(())
}

#[test]
fn a_space_with_tabs_and_none_remembered_shows_its_first_tab_in_strip_order() -> Fixture<()> {
    let mut layout = Layout::default();
    for step in [add_in(1, ""), add_in(2, ""), add_in(3, "")] {
        layout.apply(step)?;
    }
    layout.apply(Command::ActivateTab { tab: tab_id(3) })?;
    for (tab, space) in [(3, "p2"), (2, "p1"), (1, "p1")] {
        layout.apply(adopt(tab, space))?;
    }
    assert_eq!(
        shown_in(&layout, "p2"),
        Some(tab_id(3)),
        "p2 remembers its tab"
    );
    assert_eq!(
        shown_in(&layout, "p1"),
        Some(tab_id(1)),
        "p1 falls back to its first tab"
    );
    assert_eq!(
        shown_in(&layout, "p3"),
        None,
        "a space with no tabs shows its stage"
    );
    Ok(())
}

fn chat_with_an_ide_tab() -> Fixture<Layout> {
    let mut layout = Layout::default();
    let chat = opening(0, 1, Kind::Chat(1));
    for step in [Step::AddTab(0), chat, open_step(2)] {
        layout.apply(command(&step)?)?;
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
        ("opening another tab", command(&open_step(3))?),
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
    for step in [Step::AddTab(0), opening(0, 2, Kind::Settings)] {
        layout.apply(command(&step)?)?;
    }
    let before = layout.clone();
    let refused = layout.apply(Command::ShowIdeMenu { pane: pane_id(2)? });
    assert_eq!(refused, Err(Error::NotAChat(pane_id(2)?)));
    assert_eq!(layout, before, "unchanged");
    Ok(())
}

fn two_chats_with_ide_tabs() -> Fixture<Layout> {
    let mut layout = chat_with_an_ide_tab()?;
    let second = opening(0, 4, Kind::Chat(2));
    layout.apply(command(&open_step(3))?)?;
    layout.apply(command(&second)?)?;
    layout.apply(command(&open_step(5))?)?;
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
) -> Step {
    Step::Open {
        tab: 0,
        pane,
        kind,
        placement: Some((beside, Edge::Right)),
    }
}

fn standing() -> Fixture<Layout> {
    let mut layout = chat_with_an_ide_tab()?;
    for step in [
        placed(3, Kind::Settings, 1),
        Step::AddTab(1),
        opening(1, 4, Kind::Chat(2)),
        Step::AddTab(2),
    ] {
        layout.apply(command(&step)?)?;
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
            command(&opening(2, 5, Kind::Terminal))?,
        ),
        (
            "a terminal placed beside a chat",
            command(&placed(5, Kind::Terminal, 1))?,
        ),
        (
            "a terminal joining a Settings pane",
            command(&open_step(5))?,
        ),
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
