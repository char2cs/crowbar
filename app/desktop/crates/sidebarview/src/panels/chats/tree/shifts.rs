mod moves;
mod shift;
mod space_shifts;

pub(in crate::panels::chats) use moves::Moves;

use std::collections::HashMap;
use std::time::Instant;

use sidebar::{ProjectId, Tree};
use ui::Motion;

use crate::panels::chats::Listed;
use space_shifts::SpaceShifts;

#[derive(Debug, Default)]
pub(crate) struct Shifts(HashMap<ProjectId, SpaceShifts>);

impl Shifts {
    pub(in crate::panels::chats) fn follow(
        &mut self,
        (listed, tree): (&Listed, &Tree),
        project: &ProjectId,
        time: (Instant, Motion),
    ) -> Option<Moves> {
        let at = listed.iter().position(|(space, _)| &space.id == project)?;
        let space = self.0.entry(project.clone()).or_default();
        space.follow((listed, at), tree, time);
        Some(space.moves(time))
    }
}

#[cfg(test)]
mod tests {
    use crate::panels::Shifts;
    use crate::test_support::prelude::*;
    use std::time::Instant;
    use ui::Motion;

    #[gpui::test]
    fn a_space_that_is_not_listed_has_no_moves(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let listed = sidebar.update(cx, |this, _| this.listed());
        let (mut shifts, tree) = (Shifts::default(), sidebar::Tree::default());
        let time = (Instant::now(), Motion::default());
        for (project, known) in [("inv", true), ("absent", false)] {
            let moves = shifts.follow((&listed, &tree), &project.into(), time);
            assert_eq!(moves.map(|moves| moves.is_empty()), known.then_some(true));
        }
    }
}
