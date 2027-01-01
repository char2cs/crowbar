use sidebar::{Row, RowTree};

#[derive(Clone, Copy)]
pub(crate) struct Levels<'a> {
    pub(crate) drawn: &'a [Row],
    pub(crate) recorded: &'a [Row],
}

pub(super) fn level_of<'a>(
    rows: &'a [Row],
    parent: &str,
    moved: &str,
) -> Vec<&'a str> {
    let container = at(rows, parent);
    if container.is_none() && !parent.is_empty() {
        return Vec::new();
    }
    RowTree::new(rows)
        .children(container)
        .map(|index| id(rows, index))
        .filter(|row| *row != moved)
        .collect()
}

pub(super) fn at(
    rows: &[Row],
    row: &str,
) -> Option<usize> {
    rows.iter().position(|there| there.id.as_str() == row)
}

pub(super) fn id(
    rows: &[Row],
    index: usize,
) -> &str {
    rows.get(index).map_or_default(|row| row.id.as_str())
}

pub(super) fn index_between(
    (above, below): (&[&str], &[&str]),
    recorded: &[&str],
) -> usize {
    let place = |row: &&str| recorded.iter().position(|there| there == row);
    let waiting_above = above.iter().filter(|row| !recorded.contains(row)).count();
    let end = recorded.len() + waiting_above;
    below.iter().find_map(place).unwrap_or(end)
}

#[cfg(test)]
mod tests {
    use sidebar::RowKind;

    use super::*;

    #[test]
    fn a_level_lists_its_rows_without_the_moved_one() {
        let row = |id: &str, depth| Row::new(id, RowKind::Chat, depth, id);
        let rows = [row("a", 0), row("b", 1), row("c", 1), row("d", 0)];
        assert_eq!(level_of(&rows, "", "d"), ["a"]);
        assert_eq!(level_of(&rows, "a", "b"), ["c"]);
        assert_eq!(level_of(&rows, "gone", "b"), [""; 0]);
    }

    #[test]
    fn a_position_counts_what_is_there_and_lies_past_what_waits_at_the_end() {
        let drawn = ["x", "w", "y", "v"];
        let index = |cut| index_between(drawn.split_at(cut), &["x", "y"]);
        assert_eq!([0, 1, 2, 3, 4].map(index), [0, 1, 1, 3, 4]);
    }
}
