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
    cut: (usize, &[&str]),
) -> Option<Slot> {
    let (index, below) = cut;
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

    type Cut = (&'static str, usize, &'static [&'static str]);
    type Dropped = (&'static str, DropMode, &'static str, Option<Cut>);

    const DROPS: [Dropped; 9] = [
        ("a", DropMode::Before, "r", Some(("", 1, &["r"]))),
        ("a", DropMode::After, "r", Some(("", 2, &[]))),
        ("r", DropMode::After, "a", Some(("", 1, &["f"]))),
        ("g", DropMode::Before, "a", Some(("", 0, &["a", "f", "r"]))),
        ("g", DropMode::After, "f", Some(("", 2, &["r"]))),
        ("a", DropMode::After, "g", Some(("f", 1, &[]))),
        ("a", DropMode::Into, "f", Some(("f", 1, &[]))),
        ("f", DropMode::Into, "g", Some(("g", 0, &[]))),
        ("a", DropMode::Before, "missing", None),
    ];

    fn origin(moved: &str) -> &'static str {
        match moved {
            "g" => "f",
            _ => "",
        }
    }

    fn slot_of(
        moved: &str,
        (parent, index, following): Cut,
    ) -> Slot {
        Slot {
            parent: parent.to_owned(),
            from: origin(moved).to_owned(),
            index,
            following: following.iter().map(ToString::to_string).collect(),
        }
    }

    #[test]
    fn a_drop_has_a_place_among_its_new_siblings_and_names_those_that_follow() {
        let rows = rows();
        let levels = Levels {
            drawn: &rows,
            recorded: &rows,
        };
        for (moved, mode, target, wanted) in DROPS {
            let slot = slot_for(levels, (moved, target), mode);
            let wanted = wanted.map(|cut| slot_of(moved, cut));
            assert_eq!(slot, wanted, "{moved} {mode:?} {target}");
        }
    }
}
