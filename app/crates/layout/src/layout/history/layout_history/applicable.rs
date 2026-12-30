use std::collections::VecDeque;

use crate::layout::Layout;
use crate::layout::history::undo_step::UndoStep;

pub(super) fn next_step(
    steps: &mut VecDeque<UndoStep>,
    current: &Layout,
) -> Option<UndoStep> {
    let now = current.arrangement();
    let applicable =
        std::iter::from_fn(|| steps.pop_back()).filter(|step| step.arrangement.has_room_for(&now));
    let mut taken = applicable.map(|mut step| {
        step.arrangement.take_over_from(&now);
        step
    });
    taken.find(|step| step.arrangement != now)
}

#[cfg(test)]
mod tests {
    use std::collections::{BTreeMap, BTreeSet};

    use super::*;
    use crate::layout::command::Command;
    use crate::test_support::group_fixtures::{apply, fixture};
    use crate::test_support::tab_fixtures::id;

    fn step_to(layout: &Layout) -> UndoStep {
        UndoStep {
            arrangement: layout.arrangement(),
            parked: BTreeMap::new(),
            spaces: BTreeSet::new(),
        }
    }

    #[test]
    fn a_step_that_would_change_nothing_is_passed_over() {
        let older = fixture();
        let mut current = older.clone();
        apply(&mut current, Command::PinPane { pane: id("c") });
        let mut steps = VecDeque::from([step_to(&older), step_to(&current)]);
        let found = next_step(&mut steps, &current).unwrap();
        assert_eq!(found.arrangement, older.arrangement());
        assert!(steps.is_empty(), "both were taken");
    }
}
