use std::collections::VecDeque;

use crate::layout::Layout;
use crate::layout::history::undo_step::UndoStep;

pub(super) fn turn_back(
    steps: &mut VecDeque<UndoStep>,
    current: &mut Layout,
) -> Option<UndoStep> {
    let mut inverse = turn_one(steps, current)?;
    while inverse.arrangement == current.arrangement() {
        inverse = turn_one(steps, current)?;
    }
    Some(inverse)
}

fn turn_one(
    steps: &mut VecDeque<UndoStep>,
    current: &mut Layout,
) -> Option<UndoStep> {
    let step = steps.pop_back()?;
    let mut inverse = current.swap_arrangement(step).ok()?;
    hand_down(steps, &mut inverse);
    Some(inverse)
}

pub(super) fn hand_down(
    steps: &mut VecDeque<UndoStep>,
    inverse: &mut UndoStep,
) {
    let needed = inverse.arrangement.pane_ids();
    let spare: Vec<_> = inverse
        .parked
        .extract_if(.., |pane, _| !needed.contains(pane))
        .collect();
    if let Some(older) = steps.back_mut() {
        older.parked.extend(spare);
    }
}

#[cfg(test)]
mod tests {
    use std::collections::{BTreeMap, BTreeSet};

    use super::*;
    use crate::layout::command::Command;
    use crate::test_support::group_fixtures::{apply, fixture};
    use crate::test_support::tab_fixtures::{editor, id};

    fn step_to(layout: &Layout) -> UndoStep {
        UndoStep {
            arrangement: layout.arrangement(),
            parked: BTreeMap::new(),
            spaces: BTreeSet::new(),
        }
    }

    #[test]
    fn a_step_that_changes_nothing_is_passed_over() {
        let older = fixture();
        let mut current = older.clone();
        apply(&mut current, Command::PinPane { pane: id("c") });
        let mut steps = VecDeque::from([step_to(&older), step_to(&current)]);
        turn_back(&mut steps, &mut current).unwrap();
        assert_eq!(current.arrangement(), older.arrangement());
        assert!(steps.is_empty(), "both were taken");
    }

    #[test]
    fn what_a_step_no_longer_needs_is_handed_to_the_one_before() {
        let layout = fixture();
        let mut inverse = step_to(&layout);
        inverse.parked.insert(id("spare"), editor("spare"));
        let mut steps = VecDeque::from([step_to(&layout)]);
        hand_down(&mut steps, &mut inverse);
        assert!(inverse.parked.is_empty(), "given up");
        assert!(steps[0].parked.contains_key(&id("spare")), "taken on");
    }
}
