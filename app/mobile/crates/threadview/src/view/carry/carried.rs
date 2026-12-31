use gpui::{Pixels, Point, Task};
use sidebar::{DropMode, ProjectId, Row, RowId};

use crate::view::carry::aim::Aim;
use crate::view::carry::door::Door;

pub(crate) struct Carried {
    pub(crate) space: ProjectId,
    pub(crate) row: Row,
    pub(crate) at: Point<Pixels>,
    pub(crate) aim: Option<Aim>,
    pub(crate) rest: Option<(Door, Task<()>)>,
}

impl Carried {
    pub(crate) fn new(
        space: ProjectId,
        row: Row,
        at: Point<Pixels>,
    ) -> Self {
        Self {
            space,
            row,
            at,
            aim: None,
            rest: None,
        }
    }

    pub(crate) fn rests_on(
        &self,
        door: &Door,
    ) -> bool {
        self.rest.as_ref().is_some_and(|(held, _)| held == door)
    }

    pub(crate) fn gap(&self) -> Option<(RowId, DropMode)> {
        self.aim.as_ref()?.gap.clone()
    }

    pub(crate) fn is_refused(&self) -> bool {
        self.aim.as_ref().is_some_and(|aim| aim.refusal.is_some())
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};

    use super::*;
    use crate::test_support::rows::{home, thread};

    #[test]
    fn a_carried_row_is_refused_when_its_aim_is_and_rests_on_one_door() {
        const CASES: [(&str, &str, bool); 2] =
            [("locks", "ideas", false), ("later", "release", true)];
        let row = thread("later", 0, "Later");
        let at = point(px(1.0), px(1.0));
        let mut carried = Carried::new(ProjectId::from("home"), row, at);
        assert!(!carried.is_refused());
        for (subject, target, is_refused) in CASES {
            let over = (&RowId::from(target), 0.5);
            carried.aim = Some(Aim::over(&home(), &RowId::from(subject), over));
            assert_eq!(carried.is_refused(), is_refused, "{target}");
        }
        carried.rest = Some((Door::Back, Task::ready(())));
        assert!(carried.rests_on(&Door::Back));
        assert!(!carried.rests_on(&Door::Into(RowId::from("ideas"))));
    }
}
