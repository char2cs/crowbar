use std::collections::{BTreeMap, BTreeSet};

use protocol::PaneId;

use crate::identity::space_id::SpaceId;
use crate::layout::Layout;
use crate::layout::history::arrangement::Arrangement;
use crate::layout::history::undo_step::UndoStep;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

impl Layout {
    pub(crate) fn arrangement(&self) -> Arrangement {
        Arrangement {
            tabs: self.tabs.iter().map(Tab::shape).collect(),
            shown: self.shown.clone(),
        }
    }

    pub(crate) fn swap_arrangement(
        &mut self,
        step: UndoStep,
    ) -> Result<UndoStep, UndoStep> {
        let Some((next, inverse)) = self.restored(&step) else {
            return Err(step);
        };
        *self = next;
        Ok(inverse)
    }

    fn restored(
        &self,
        step: &UndoStep,
    ) -> Option<(Self, UndoStep)> {
        let before = self.arrangement();
        let mut next = self.clone();
        let mut pool = step.parked.clone();
        pool.extend(next.tabs.iter_mut().flat_map(Tab::take_instances));
        let mut arrangement = step.arrangement.clone();
        arrangement.take_over_from(&before, &pool);
        next.seat(arrangement, &mut pool, &step.spaces);
        let inverse = UndoStep {
            arrangement: before,
            parked: pool,
            spaces: step.spaces.clone(),
        };
        next.validate().is_ok().then_some((next, inverse))
    }

    fn seat(
        &mut self,
        arrangement: Arrangement,
        pool: &mut BTreeMap<PaneId, PaneInstance>,
        changed: &BTreeSet<SpaceId>,
    ) {
        let Arrangement { tabs, shown } = arrangement;
        self.tabs = tabs
            .into_iter()
            .map(|shape| Tab::from_shape(shape, pool))
            .collect();
        let restored: Vec<PaneId> = self.tabs.iter().flat_map(Tab::pane_ids).collect();
        self.composers.forget(&restored);
        self.restore_shown(shown, changed);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::layout::command::Command;
    use crate::layout::tree::split::split_node::SplitNode;
    use crate::test_support::layout_fixtures::sample;
    use crate::test_support::tab_fixtures::id;

    #[test]
    fn swapping_in_an_arrangement_keeps_live_panes_and_parks_the_rest() {
        let mut layout = sample();
        let before = layout.arrangement();
        let removed = layout
            .execute(Command::ClosePane { pane: id("b") })
            .unwrap();
        let step = UndoStep {
            arrangement: before.clone(),
            parked: removed
                .into_iter()
                .map(|p| (p.pane_id.clone(), p))
                .collect(),
            spaces: [SpaceId::default()].into_iter().collect(),
        };
        let after_close = layout.arrangement();
        let inverse = layout.swap_arrangement(step).unwrap();
        assert_eq!(layout.arrangement(), before, "arrangement back");
        assert_eq!(layout.pane_count(), 3, "pane back");
        assert!(
            inverse.parked.is_empty() && inverse.arrangement == after_close,
            "inverse: {inverse:?}"
        );
        layout.validate().unwrap();
    }

    #[test]
    fn an_arrangement_naming_a_vanished_pane_is_refused_untouched() {
        let mut layout = sample();
        let before = layout.clone();
        let mut arrangement = layout.arrangement();
        arrangement.tabs[0].tree = Some(SplitNode::leaf(id("ghost")));
        let step = UndoStep {
            arrangement,
            parked: BTreeMap::new(),
            spaces: BTreeSet::new(),
        };
        assert!(layout.swap_arrangement(step).is_err(), "refused");
        assert_eq!(layout, before, "layout untouched");
    }
}
