use gpui::{Pixels, Point, Task};
use sidebar::{DropRefusal, Row};

use crate::view::carry::aim::Aim;
use crate::view::carry::door::Door;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;

pub(crate) struct Carried {
    pub(crate) parting: Parting,
    pub(crate) row: Row,
    pub(crate) at: Point<Pixels>,
    pub(crate) aim: Option<Aim>,
    pub(crate) refused: Option<DropRefusal>,
    pub(crate) rest: Option<(Door, Task<()>)>,
}

impl Carried {
    pub(crate) fn new(
        parting: Parting,
        row: Row,
        at: Point<Pixels>,
    ) -> Self {
        Self {
            parting,
            row,
            at,
            aim: None,
            refused: None,
            rest: None,
        }
    }

    pub(crate) fn rests_on(
        &self,
        door: &Door,
    ) -> bool {
        self.rest.as_ref().is_some_and(|(held, _)| held == door)
    }

    pub(crate) fn gap(&self) -> Option<Room> {
        self.aim.as_ref()?.gap.clone()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};
    use sidebar::{ProjectId, RowId};

    use super::*;
    use crate::test_support::rows::{home, thread};

    #[test]
    fn a_carried_row_has_the_gap_of_its_aim_and_rests_on_one_door() {
        let row = thread("locks", 0, "Lock files");
        let parting = Parting::new(ProjectId::from("home"), row.id.clone(), (54.0, 54.0));
        let mut carried = Carried::new(parting, row, point(px(1.0), px(1.0)));
        assert_eq!(carried.gap(), None);
        let over = (&RowId::from("ideas"), 0.1);
        carried.aim = Some(Aim::over(&home(), &RowId::from("locks"), over));
        assert_eq!(carried.gap(), Some(Room::Before(RowId::from("ideas"))));
        carried.rest = Some((Door::Back, Task::ready(())));
        assert!(carried.rests_on(&Door::Back));
        assert!(!carried.rests_on(&Door::Into(RowId::from("ideas"))));
    }
}
