#[path = "support/fixture.rs"]
mod fixture;
#[path = "support/invariants.rs"]
mod invariants;
#[path = "support/steps.rs"]
mod steps;

use std::collections::BTreeMap;

use layout::{
    Command, Layout, LayoutHistory, MAX_PANES_PER_TAB, PaneInstance, Rect, SpaceId, Tab, TabId,
};
use proptest::prelude::*;
use protocol::{PaneId, PaneState, PaneTypeId, Params};
use serde_json::json;

use crate::fixture::{Fixture, Kind, SCREEN, pane_id, tab_id};
use crate::invariants::check_transition;
use crate::steps::{Move, Step, command, sequence, session};

fn failed(error: &dyn std::error::Error) -> TestCaseError {
    TestCaseError::fail(error.to_string())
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
        while history.can_undo() {
            history.undo();
            history.layout().validate().unwrap();
        }
        prop_assert_eq!(without_composers(history.layout()), Layout::default());
        while history.can_redo() {
            history.redo();
            history.layout().validate().unwrap();
        }
        prop_assert_eq!(without_composers(history.layout()), without_composers(&last));
    }

    #[test]
    fn each_undo_returns_to_the_layout_before_that_step(steps in sequence()) {
        let structural: Vec<Step> = steps
            .into_iter()
            .filter(|s| !matches!(s, Step::Activate(_) | Step::Focus(_) | Step::Resize(..) | Step::Reset(_) | Step::SetState(..) | Step::Fix(_) | Step::Unfix(_)))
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
    fn every_move_leaves_a_loadable_layout_and_keeps_what_is_fixed(
        session in session(),
    ) {
        let mut history = start(session.room).map_err(|error| failed(&*error))?;
        for one in &session.moves {
            let before = fixed_by_chat(history.layout());
            let kept = play(&mut history, one).map_err(|error| failed(&*error))?;
            let valid = history.layout().validate();
            prop_assert!(valid.is_ok(), "{one:?}: {valid:?}");
            prop_assert!(!kept || still_fixed(&before, history.layout()), "{one:?}");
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

fn filler(index: usize) -> Fixture<PaneInstance> {
    Ok(PaneInstance {
        pane_id: PaneId::new(format!("f{index}"))?,
        type_id: PaneTypeId::new("core.terminal")?,
        params: Params::default(),
        state: PaneState::default(),
    })
}

fn start(room: Option<usize>) -> Fixture<LayoutHistory> {
    let mut history = LayoutHistory::default();
    let fillers = room.map_or(0, |room| MAX_PANES_PER_TAB - 1 - room);
    history.apply(command(&Step::AddTab(0))?)?;
    history.apply(command(&opening(0, 0, Kind::Chat(0)))?)?;
    for index in 0..fillers {
        history.apply(beside_the_first(filler(index)?)?)?;
    }
    Ok(history)
}

fn beside_the_first(instance: PaneInstance) -> Fixture<Command> {
    Ok(Command::OpenPaneInGroup {
        instance,
        onto: pane_id(0)?,
        index: None,
    })
}

fn play(
    history: &mut LayoutHistory,
    one: &Move,
) -> Fixture<bool> {
    match one {
        Move::Apply(step) => {
            history.apply(command(step)?).ok();
            Ok(false)
        },
        Move::Undo => {
            history.undo();
            Ok(true)
        },
        Move::Redo => {
            history.redo();
            Ok(true)
        },
        Move::Withdraw(pane) => {
            history.withdraw(&pane_id(*pane)?).ok();
            Ok(false)
        },
    }
}

fn fixed_by_chat(layout: &Layout) -> BTreeMap<PaneId, PaneId> {
    let tabs = layout.tabs().iter();
    let panes = tabs.flat_map(|tab| tab.pane_ids().into_iter().map(move |pane| (tab, pane)));
    let groups = panes.filter_map(|(tab, pane)| tab.group_of(&pane));
    groups
        .filter_map(|group| Some((group.chat()?.clone(), group.fixed()?.clone())))
        .collect()
}

fn still_fixed(
    before: &BTreeMap<PaneId, PaneId>,
    after: &Layout,
) -> bool {
    let now = fixed_by_chat(after);
    let mut stayed = before
        .iter()
        .filter(|(chat, _)| after.tab_of(chat).is_some());
    stayed.all(|(chat, fixed)| now.get(chat) == Some(fixed))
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
