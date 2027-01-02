use std::collections::{HashMap, HashSet};

use sidebar::{Row, RowId};

use crate::panels::chats::tree::shifts::shift::WHOLE;

#[derive(Debug, Default)]
pub(in crate::panels::chats) struct Moves {
    pub(super) values: HashMap<RowId, (f32, f32)>,
    pub(super) closing: HashSet<RowId>,
}

impl Moves {
    pub(in crate::panels::chats) fn is_empty(&self) -> bool {
        self.values.is_empty()
    }

    pub(in crate::panels::chats) fn closing(&self) -> HashSet<RowId> {
        self.closing.clone()
    }

    pub(in crate::panels::chats) fn steps_of(
        &self,
        row: &Row,
    ) -> f32 {
        let value = self.values.get(&row.id);
        value.map_or(0.0, |(depth, _)| depth - f32::from(row.depth))
    }

    pub(in crate::panels::chats) fn share_of(
        &self,
        row: &RowId,
    ) -> f32 {
        self.values.get(row).map_or(WHOLE, |(_, share)| *share)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::chat;

    #[test]
    fn a_row_that_moves_is_off_its_step_and_every_other_row_is_at_rest() {
        let row = chat("Talk");
        let still = Moves::default();
        assert!(still.is_empty());
        assert_eq!(
            (still.steps_of(&row), still.share_of(&row.id)),
            (0.0, WHOLE)
        );
        let moving = Moves {
            values: [(row.id.clone(), (1.5, 0.25))].into(),
            closing: [row.id.clone()].into(),
        };
        assert!(!moving.is_empty());
        assert_eq!(
            (moving.steps_of(&row), moving.share_of(&row.id)),
            (0.5, 0.25)
        );
        assert_eq!(moving.closing(), [row.id].into());
    }
}
