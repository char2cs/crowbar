use std::collections::{BTreeMap, BTreeSet};

use layout::{Layout, Tab, TabId};
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::fixture::{Fixture, pane_id, panes, tab_id};
use crate::steps::Step;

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

pub(crate) fn check_transition(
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
        Step::Open { .. }
        | Step::OpenInGroup { .. }
        | Step::OpenPage(..)
        | Step::OpenComposed(..) => {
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
