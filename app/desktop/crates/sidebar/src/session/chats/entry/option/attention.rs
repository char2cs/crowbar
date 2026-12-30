use serde::{Deserialize, Serialize};

use crate::session::Row;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, PartialOrd, Ord, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Attention {
    #[default]
    #[serde(alias = "none")]
    Quiet,
    Waiting,
    Failed,
}

impl Attention {
    #[must_use]
    pub fn worst(rows: &[Row]) -> Self {
        rows.iter()
            .map(|row| row.attention)
            .max()
            .unwrap_or_default()
    }

    #[must_use]
    pub fn below(
        rows: &[Row],
        at: usize,
    ) -> Self {
        let Some((top, rest)) = rows.get(at..).and_then(<[Row]>::split_first) else {
            return Self::Quiet;
        };
        let beneath = rest.iter().take_while(|row| row.depth > top.depth);
        beneath.map(|row| row.attention).max().unwrap_or_default()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    fn rows() -> Vec<Row> {
        let calm = |id: &str, depth| Row::new(id, RowKind::Folder, depth, id);
        let mut rows = vec![
            calm("group", 0),
            calm("waits", 1),
            calm("fails", 2),
            calm("beside", 0),
        ];
        rows[1].attention = Attention::Waiting;
        rows[2].attention = Attention::Failed;
        rows
    }

    #[test]
    fn the_worst_of_what_is_inside_counts_and_never_the_row_itself() {
        let cases = [
            (0, Attention::Failed),
            (1, Attention::Failed),
            (2, Attention::Quiet),
            (3, Attention::Quiet),
            (9, Attention::Quiet),
        ];
        for (at, expected) in cases {
            assert_eq!(Attention::below(&rows(), at), expected, "below row {at}");
        }
    }

    #[test]
    fn a_space_wears_the_worst_of_all_its_rows() {
        let cases = [
            (0..4, Attention::Failed),
            (0..2, Attention::Waiting),
            (3..4, Attention::Quiet),
            (0..0, Attention::Quiet),
        ];
        for (range, expected) in cases {
            let rows = rows();
            assert_eq!(
                Attention::worst(&rows[range.clone()]),
                expected,
                "{range:?}"
            );
        }
    }
}
