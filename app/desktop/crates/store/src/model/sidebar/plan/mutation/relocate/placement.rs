use sidebar::{DropMode, Row, RowTree};

use crate::model::sidebar::plan::mutation::relocate::levels::{
    Levels, at, id, index_between, level_of,
};
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;

pub(crate) fn slot_for(
    rows: Levels<'_>,
    (moved, target): (&str, &str),
    mode: DropMode,
) -> Option<Slot> {
    let over = at(rows.drawn, target)?;
    let container = match mode {
        DropMode::Into => Some(over),
        DropMode::Before | DropMode::After => RowTree::new(rows.drawn).parent(over),
    };
    let parent = container.map_or_default(|index| id(rows.drawn, index));
    let level = level_of(rows.drawn, parent, moved);
    let beside = level.iter().position(|row| *row == target);
    let cut = match mode {
        DropMode::Into => level.len(),
        DropMode::Before => beside.unwrap_or(level.len()),
        DropMode::After => beside.map_or(level.len(), |at| at + 1),
    };
    let there = level_of(rows.recorded, parent, moved);
    let halves = level.split_at(cut);
    let index = index_between(halves, &there);
    slot(rows.recorded, (moved, parent), (index, halves.1))
}

pub(crate) fn slot_at_the_top(
    rows: Levels<'_>,
    moved: &str,
) -> Option<Slot> {
    let level = level_of(rows.drawn, "", moved);
    let there = level_of(rows.recorded, "", moved);
    slot(
        rows.recorded,
        (moved, ""),
        (index_between((&level, &[]), &there), &[]),
    )
}

fn slot(
    recorded: &[Row],
    (moved, parent): (&str, &str),
    (index, below): (usize, &[&str]),
) -> Option<Slot> {
    let from = RowTree::new(recorded).parent(at(recorded, moved)?);
    Some(Slot {
        parent: parent.to_owned(),
        from: from.map_or_default(|index| id(recorded, index).to_owned()),
        index,
        following: below.iter().map(|row| (*row).to_owned()).collect(),
    })
}

#[cfg(test)]
mod tests {
    use sidebar::RowKind;

    use super::*;

    fn rows() -> Vec<Row> {
        let row = |id: &str, kind, depth| Row::new(id, kind, depth, id);
        vec![
            row("a", RowKind::Chat, 0),
            row("f", RowKind::Folder, 0),
            row("g", RowKind::Chat, 1),
            row("r", RowKind::Folder, 0),
        ]
    }

    fn slotted(
        rows_moved: (&str, &str),
        mode: DropMode,
    ) -> Option<(String, usize)> {
        let rows = rows();
        let levels = Levels {
            drawn: &rows,
            recorded: &rows,
        };
        slot_for(levels, rows_moved, mode).map(|slot| (slot.parent, slot.index))
    }

    #[test]
    fn before_and_after_count_among_the_siblings_with_the_moved_row_lifted_out() {
        let top = |index| Some((String::new(), index));
        assert_eq!(slotted(("a", "r"), DropMode::Before), top(1));
        assert_eq!(
            slotted(("a", "r"), DropMode::After),
            top(2),
            "a folder counts"
        );
        assert_eq!(slotted(("r", "a"), DropMode::After), top(1));
        assert_eq!(slotted(("a", "g"), DropMode::After), Some(("f".into(), 1)));
    }

    #[test]
    fn a_slot_names_the_rows_that_follow_it() {
        let rows = rows();
        let levels = Levels {
            drawn: &rows,
            recorded: &rows,
        };
        const CASES: [((&str, &str), DropMode, &[&str]); 4] = [
            (("g", "a"), DropMode::Before, &["a", "f", "r"]),
            (("g", "f"), DropMode::After, &["r"]),
            (("f", "a"), DropMode::After, &["r"]),
            (("a", "f"), DropMode::Into, &[]),
        ];
        for (pair, mode, following) in CASES {
            let slot = slot_for(levels, pair, mode).unwrap();
            assert_eq!(slot.following, following, "{mode:?} {pair:?}");
        }
        let top = slot_at_the_top(levels, "a").unwrap();
        assert_eq!(top.following, [""; 0]);
    }

    #[test]
    fn into_appends_to_the_container_and_an_unknown_row_has_no_slot() {
        assert_eq!(slotted(("a", "f"), DropMode::Into), Some(("f".into(), 1)));
        assert_eq!(slotted(("f", "g"), DropMode::Into), Some(("g".into(), 0)));
        assert_eq!(slotted(("a", "missing"), DropMode::Before), None);
    }
}
