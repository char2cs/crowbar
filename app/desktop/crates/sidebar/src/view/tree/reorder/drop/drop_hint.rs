use crate::session::{DropMode, Nesting, Place, Row, RowId, RowKind};
use crate::view::tree::reorder::drop::{DropModes, FolderTarget};

#[derive(Debug, Clone, PartialEq)]
pub struct DropHint {
    pub over: RowId,
    pub row: RowId,
    pub mode: DropMode,
}

impl DropHint {
    pub fn resolve(
        rows: &[Row],
        subject: &RowId,
        over: (&RowId, f32),
        folded: impl Fn(&RowId) -> bool,
    ) -> Option<Self> {
        let (target, ratio) = over;
        let index = |id: &RowId| rows.iter().position(|row| &row.id == id);
        let (dragged, over) = (index(subject)?, index(target)?);
        let folder = match rows.get(over)?.kind {
            RowKind::Folder => FolderTarget::Yes,
            RowKind::Chat => FolderTarget::No,
        };
        let mode = DropModes::allowed(rows, dragged, over).at(ratio, folder)?;
        let hint = Self {
            over: target.clone(),
            row: target.clone(),
            mode,
        };
        if rows.get(over)?.place == Place::Waiting {
            return Self::above_the_waiting(rows, (dragged, over));
        }
        let reparents = mode == DropMode::After && opens_children(rows, over, &folded);
        if !reparents {
            return Some(hint);
        }
        Self::first_child(rows, (dragged, over))
    }

    fn above_the_waiting(
        rows: &[Row],
        (subject, target): (usize, usize),
    ) -> Option<Self> {
        let over = rows.get(target)?;
        let held = |row: &Row| row.place == Place::Held || row.depth != over.depth;
        let first = rows
            .get(..target)?
            .iter()
            .rposition(held)
            .map_or(0, |at| at + 1);
        let allowed = DropModes::allowed(rows, subject, first).contains(DropMode::Before);
        allowed.then(|| Self {
            over: over.id.clone(),
            row: rows
                .get(first)
                .map_or_else(|| over.id.clone(), |row| row.id.clone()),
            mode: DropMode::Before,
        })
    }

    fn first_child(
        rows: &[Row],
        (subject, parent): (usize, usize),
    ) -> Option<Self> {
        let child = rows.get(parent + 1)?;
        let allowed = DropModes::allowed(rows, subject, parent + 1).contains(DropMode::Before);
        if !allowed {
            return None;
        }
        Some(Self {
            over: rows.get(parent)?.id.clone(),
            row: child.id.clone(),
            mode: DropMode::Before,
        })
    }
}

fn opens_children(
    rows: &[Row],
    index: usize,
    folded: &impl Fn(&RowId) -> bool,
) -> bool {
    let Some(row) = rows.get(index) else {
        return false;
    };
    let below = rows
        .get(index + 1)
        .is_some_and(|next| next.depth > row.depth);
    row.nesting == Nesting::Parent && below && !folded(&row.id)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Operation, OperationPhase};

    const HEIGHT: f32 = 36.0;

    type Case = (&'static str, &'static str, f32, Option<DropMode>);

    fn rows() -> Vec<Row> {
        vec![
            Row::new("a", RowKind::Chat, 1, "a"),
            Row::new("b", RowKind::Chat, 1, "b"),
            Row::new("f", RowKind::Folder, 1, "f"),
        ]
    }

    fn hinted(
        rows: &[Row],
        (subject, target): (&str, &str),
        y: f32,
    ) -> Option<DropHint> {
        let over = (&RowId::from(target), y / HEIGHT);
        DropHint::resolve(rows, &RowId::from(subject), over, |_| false)
    }

    #[test]
    fn the_pointer_height_picks_the_placement() {
        const CASES: [Case; 7] = [
            ("a", "b", 2.0, Some(DropMode::Before)),
            ("a", "b", 18.0, Some(DropMode::Into)),
            ("a", "b", 34.0, Some(DropMode::After)),
            ("a", "f", 5.0, Some(DropMode::Before)),
            ("a", "f", 18.0, Some(DropMode::Into)),
            ("a", "a", 18.0, None),
            ("a", "missing", 18.0, None),
        ];
        for (subject, target, y, want) in CASES {
            let got = hinted(&rows(), (subject, target), y).map(|hint| hint.mode);
            assert_eq!(got, want, "{subject} over {target} at {y}");
        }
    }

    fn waiting(id: &str) -> Row {
        let mut row = Row::new(id, RowKind::Chat, 1, id);
        row.place = Place::Waiting;
        let reason = "no".into();
        let phase = OperationPhase::Failed { reason };
        row.operation = Some(Operation {
            label: "New thread".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    fn waiting_at_the_end() -> Vec<Row> {
        let mut rows = rows();
        rows.extend([waiting("w1"), waiting("w2")]);
        rows
    }

    #[test]
    fn nothing_is_offered_after_a_row_the_engine_does_not_hold() {
        for (target, y) in [("w1", 34.0), ("w2", 2.0), ("w2", 34.0)] {
            lands_above_the_first(target, y);
        }
    }

    fn lands_above_the_first(
        target: &str,
        y: f32,
    ) {
        let hint = hinted(&waiting_at_the_end(), ("a", target), y);
        let hint = hint.expect("a slot");
        let aimed = (hint.row, hint.mode);
        assert_eq!(aimed, (RowId::from("w1"), DropMode::Before), "{target}");
    }

    fn family() -> Vec<Row> {
        let mut parent = Row::new("p", RowKind::Folder, 1, "p");
        parent.nesting = Nesting::Parent;
        vec![
            Row::new("a", RowKind::Chat, 1, "a"),
            parent,
            Row::new("c", RowKind::Chat, 2, "c"),
        ]
    }

    #[test]
    fn after_an_expanded_parent_is_its_first_child_slot() {
        let open = hinted(&family(), ("a", "p"), 35.0).expect("a slot");
        assert_eq!(
            (open.row, open.mode),
            (RowId::from("c"), DropMode::Before),
            "open"
        );
        let over = (&RowId::from("p"), 35.0 / HEIGHT);
        let shut = DropHint::resolve(&family(), &RowId::from("a"), over, |_| true).expect("a slot");
        assert_eq!(
            (shut.row, shut.mode),
            (RowId::from("p"), DropMode::After),
            "folded"
        );
    }
}
