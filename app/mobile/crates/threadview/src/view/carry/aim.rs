use sidebar::{DropHint, DropMode, DropModes, DropRefusal, FolderTarget, Row, RowId};

use crate::view::carry::door::Door;
use crate::view::carry::room::Room;

const PAST_THE_END: f32 = 1.0;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct Aim {
    pub(crate) hint: Option<DropHint>,
    pub(crate) refusal: Option<DropRefusal>,
    pub(crate) door: Option<Door>,
    pub(crate) gap: Option<Room>,
}

impl Aim {
    pub(crate) fn over(
        rows: &[Row],
        subject: &RowId,
        over: (&RowId, f32),
    ) -> Self {
        let (target, ratio) = over;
        let is_shut = |id: &RowId| rows.iter().any(|row| &row.id == id && row.is_container());
        let hint = DropHint::resolve(rows, subject, over, is_shut);
        let is_middle = DropModes::ALL.at(ratio, FolderTarget::Yes) == Some(DropMode::Into);
        let opens = is_middle && target != subject && is_shut(target);
        Self {
            door: opens.then(|| Door::Into(target.clone())),
            ..Self::at(rows, (subject, target), hint)
        }
    }

    pub(crate) fn into(
        rows: &[Row],
        subject: &RowId,
        target: &RowId,
    ) -> Self {
        let hint = DropHint::resolve(rows, subject, (target, 0.5), |_| true)
            .filter(|hint| hint.mode == DropMode::Into);
        Self::at(rows, (subject, target), hint)
    }

    pub(crate) fn after(
        rows: &[Row],
        subject: &RowId,
        target: &RowId,
    ) -> Self {
        let hint = DropHint::resolve(rows, subject, (target, PAST_THE_END), |_| true)
            .filter(|hint| hint.mode != DropMode::Into);
        Self::at(rows, (subject, target), hint)
    }

    pub(crate) fn out_of(
        rows: &[Row],
        subject: &RowId,
        page: &RowId,
    ) -> Self {
        Self {
            door: Some(Door::Back),
            ..Self::after(rows, subject, page)
        }
    }

    pub(crate) fn in_room(
        rows: &[Row],
        subject: &RowId,
        room: &Room,
    ) -> Option<Self> {
        match room {
            Room::Home => None,
            Room::Before(row) => Some(Self::over(rows, subject, (row, 0.0))),
            Room::After(row) => Some(Self::after(rows, subject, row)),
            Room::Into(row) => Some(Self::into(rows, subject, row)),
        }
    }

    fn at(
        rows: &[Row],
        pair: (&RowId, &RowId),
        hint: Option<DropHint>,
    ) -> Self {
        let (subject, _) = pair;
        Self {
            refusal: refused(rows, pair, hint.as_ref()),
            door: None,
            gap: hint.as_ref().map(|hint| gap(rows, subject, hint)),
            hint,
        }
    }
}

fn gap(
    rows: &[Row],
    subject: &RowId,
    hint: &DropHint,
) -> Room {
    let mut onward = rows.iter().skip_while(|row| row.id != hint.row);
    let depth = onward.next().map(|row| row.depth);
    let mut lifted = None;
    let next = onward.find(|row| {
        let is_inside = lifted.is_some_and(|top| row.depth > top);
        if &row.id == subject {
            lifted = Some(row.depth);
            return false;
        }
        !is_inside && Some(row.depth) <= depth
    });
    let beside = next.filter(|next| hint.mode == DropMode::After && Some(next.depth) == depth);
    beside.map_or_else(
        || Room::of(hint.row.clone(), hint.mode),
        |next| Room::Before(next.id.clone()),
    )
}

fn refused(
    rows: &[Row],
    pair: (&RowId, &RowId),
    hint: Option<&DropHint>,
) -> Option<DropRefusal> {
    if hint.is_some() {
        return None;
    }
    DropRefusal::over(rows, pair)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::rows::home;

    type Landing = Option<(&'static str, DropMode)>;
    type Case = (&'static str, &'static str, f32, Landing);

    fn landing(aim: &Aim) -> Option<(&str, DropMode)> {
        let hint = aim.hint.as_ref()?;
        Some((hint.row.as_str(), hint.mode))
    }

    #[test]
    fn a_row_lands_beside_or_in_what_is_under_the_finger() {
        const CASES: [Case; 6] = [
            ("locks", "ideas", 0.1, Some(("ideas", DropMode::Before))),
            ("locks", "ideas", 0.5, Some(("ideas", DropMode::Into))),
            ("locks", "ideas", 0.9, Some(("ideas", DropMode::After))),
            ("game", "locks", 0.9, Some(("locks", DropMode::After))),
            ("locks", "locks", 0.5, None),
            ("later", "release", 0.5, None),
        ];
        for (subject, target, ratio, wanted) in CASES {
            let over = (&RowId::from(target), ratio);
            let aim = Aim::over(&home(), &RowId::from(subject), over);
            assert_eq!(landing(&aim), wanted, "{subject} over {target} at {ratio}");
        }
    }

    #[test]
    fn under_a_row_and_over_the_next_is_one_place() {
        let row = |id: &str| RowId::from(id);
        let cases: [(&str, &str, f32, Room); 6] = [
            ("locks", "crowbar", 0.9, Room::Before(row("ideas"))),
            ("locks", "ideas", 0.1, Room::Before(row("ideas"))),
            ("locks", "ideas", 0.5, Room::Into(row("ideas"))),
            ("locks", "game", 0.9, Room::Before(row("map"))),
            ("locks", "map", 0.9, Room::After(row("map"))),
            ("ideas", "crowbar", 0.9, Room::Before(row("locks"))),
        ];
        for (subject, target, ratio, room) in cases {
            let over = (&row(target), ratio);
            let aim = Aim::over(&home(), &row(subject), over);
            assert_eq!(aim.gap, Some(room), "{subject} over {target} at {ratio}");
        }
    }

    #[test]
    fn a_gap_is_aimed_at_as_what_opened_it() {
        let locks = RowId::from("locks");
        for (target, ratio) in [("ideas", 0.1), ("map", 0.9), ("game", 0.9)] {
            let opened = Aim::over(&home(), &locks, (&RowId::from(target), ratio));
            let room = opened.gap.clone().expect("a gap");
            let again = Aim::in_room(&home(), &locks, &room).expect("a place");
            assert_eq!(again.gap, Some(room), "{target}");
        }
        assert_eq!(Aim::in_room(&home(), &locks, &Room::Home), None);
    }

    #[test]
    fn what_the_desktop_refuses_is_refused_in_its_words() {
        let over = (&RowId::from("release"), 0.5);
        let aim = Aim::over(&home(), &RowId::from("later"), over);
        let reason = aim.refusal.map(|refusal| refusal.reason);
        assert_eq!(reason.as_deref(), Some("Can't move Later there"));
        assert_eq!(aim.door, Some(Door::Into(RowId::from("release"))));
    }

    #[test]
    fn the_way_out_puts_a_row_after_the_page_it_was_on() {
        let page = RowId::from("ideas");
        let aim = Aim::out_of(&home(), &RowId::from("game"), &page);
        assert_eq!(landing(&aim), Some(("ideas", DropMode::After)));
        assert_eq!(aim.door, Some(Door::Back));
        let last = Aim::into(&home(), &RowId::from("locks"), &page);
        assert_eq!(landing(&last), Some(("ideas", DropMode::Into)));
    }
}
