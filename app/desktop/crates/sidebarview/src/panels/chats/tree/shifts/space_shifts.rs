use std::collections::{HashMap, HashSet};
use std::rc::{Rc, Weak};
use std::time::Instant;

use sidebar::{Project, ProjectTree, Row, RowId, Tree, TreeShape};
use ui::Motion;

use crate::panels::chats::Listed;
use crate::panels::chats::tree::shifts::moves::Moves;
use crate::panels::chats::tree::shifts::shift::{GONE, Shift, WHOLE};

type Seen = (Weak<[(Project, ProjectTree)]>, TreeShape);

#[derive(Debug, Default)]
pub(super) struct SpaceShifts {
    rows: HashMap<RowId, Shift>,
    seen: Option<Seen>,
}

impl SpaceShifts {
    pub(super) fn follow(
        &mut self,
        (listed, space): (&Listed, usize),
        tree: &Tree,
        time: (Instant, Motion),
    ) {
        if self.has_seen(listed, tree) {
            return;
        }
        let rows = listed.get(space).map_or(&[][..], |(_, found)| &found.rows);
        let ends = ends_of(rows, tree);
        if !(ends.is_empty() && self.rows.is_empty()) {
            self.send(rows, &ends, time);
        }
        self.seen = Some((Rc::downgrade(listed), tree.shape()));
    }

    pub(super) fn moves(
        &self,
        time: (Instant, Motion),
    ) -> Moves {
        let running = self.rows.iter().filter(|(_, shift)| shift.is_running(time));
        let closing = running.clone().filter(|(_, shift)| shift.closes());
        Moves {
            closing: closing.map(|(row, _)| row.clone()).collect(),
            values: running
                .map(|(row, shift)| (row.clone(), shift.value(time)))
                .collect(),
        }
    }

    fn has_seen(
        &self,
        listed: &Listed,
        tree: &Tree,
    ) -> bool {
        self.seen.as_ref().is_some_and(|(seen, shape)| {
            Weak::ptr_eq(seen, &Rc::downgrade(listed)) && *shape == tree.shape()
        })
    }

    fn send(
        &mut self,
        rows: &[Row],
        ends: &HashMap<&RowId, (f32, f32)>,
        time: (Instant, Motion),
    ) {
        let mut held = std::mem::take(&mut self.rows);
        let is_first_sight = self.seen.is_none();
        let sent = rows.iter().filter_map(|row| {
            let listed = (f32::from(row.depth), WHOLE);
            let end = ends.get(&row.id).copied();
            let start = end.filter(|_| is_first_sight).unwrap_or(listed);
            let started = end.map(|_| Shift::resting(start));
            let mut shift = held.remove(&row.id).or(started)?;
            shift.go_to(end.unwrap_or(listed), time);
            let stays = end.is_some() || shift.is_running(time);
            stays.then(|| (row.id.clone(), shift))
        });
        self.rows = sent.collect();
    }
}

fn ends_of<'a>(
    rows: &'a [Row],
    tree: &Tree,
) -> HashMap<&'a RowId, (f32, f32)> {
    let Some(drawn) = tree.drawn(rows, &HashSet::new()) else {
        return HashMap::new();
    };
    let depths: HashMap<&RowId, u8> = drawn.iter().map(|row| (&row.id, row.depth)).collect();
    let ends = rows.iter().filter_map(|row| match depths.get(&row.id) {
        Some(depth) if *depth == row.depth => None,
        Some(depth) => Some((&row.id, (f32::from(*depth), WHOLE))),
        None => Some((&row.id, (f32::from(row.depth), GONE))),
    });
    ends.collect()
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use sidebar::{DemoShell, RowKind, SpaceList as _};

    use super::*;
    use crate::test_support::git_thread;

    fn listed() -> Listed {
        let rows = vec![
            Row::new("lead", RowKind::Chat, 0, "Lead"),
            Row::new("sub", RowKind::Chat, 1, "Sub"),
            git_thread("nested", 1),
        ];
        let tree = ProjectTree {
            rows,
            ..ProjectTree::default()
        };
        let project = DemoShell::rich().projects().remove(0);
        Rc::from(vec![(project, tree)])
    }

    fn held_after(before: Option<&Tree>) -> (Moves, Moves, Moves) {
        let (listed, start) = (listed(), Instant::now());
        let at = |millis| (start + Duration::from_millis(millis), Motion::default());
        let (mut shifts, mut tree) = (SpaceShifts::default(), Tree::default());
        if let Some(seen) = before {
            shifts.follow((&listed, 0), seen, at(0));
        }
        let lead = &listed[0].1.rows[0];
        tree.request_removal(lead, start);
        shifts.follow((&listed, 0), &tree, at(0));
        let (held, landed) = (shifts.moves(at(90)), shifts.moves(at(180)));
        tree.keep(&lead.id);
        shifts.follow((&listed, 0), &tree, at(180));
        (held, landed, shifts.moves(at(270)))
    }

    #[test]
    fn a_hold_made_in_sight_glides_and_one_met_later_is_already_settled() {
        for (before, moving) in [(Some(&Tree::default()), 2), (None, 0)] {
            let (held, landed, back) = held_after(before);
            assert_eq!(held.values.len(), moving, "{before:?}");
            assert!(landed.is_empty(), "landed");
            assert_eq!(back.values.len(), 2, "they glide back");
            assert!(back.closing.is_empty(), "nothing closes");
        }
    }
}
