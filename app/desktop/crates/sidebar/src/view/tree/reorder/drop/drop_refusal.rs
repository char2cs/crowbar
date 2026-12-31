use crate::session::{DropMode, Row, RowId};
use crate::view::tree::reorder::drop::DropModes;

const OTHER_HOME: &str = "A row stays in the project home or the repo it belongs to";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DropRefusal {
    pub title: Option<&'static str>,
    pub reason: String,
}

impl DropRefusal {
    pub fn over(
        rows: &[Row],
        (subject, target): (&RowId, &RowId),
    ) -> Option<Self> {
        let (dragged, over) = (position(rows, subject)?, position(rows, target)?);
        if dragged == over {
            return None;
        }
        let allowed = DropModes::allowed(rows, dragged, over);
        let elsewhere = DropModes::leaves_home(rows, dragged, over);
        if elsewhere && !allowed.contains(DropMode::Into) {
            return Some(Self::away_from_home());
        }
        if allowed != DropModes::NONE {
            return None;
        }
        Some(Self::unnamed(rows.get(dragged)?))
    }

    fn away_from_home() -> Self {
        Self {
            title: Some("Move"),
            reason: OTHER_HOME.to_owned(),
        }
    }

    #[must_use]
    pub fn unnamed(row: &Row) -> Self {
        let label = Some(row.label.as_str()).filter(|label| !label.is_empty());
        let named = label.unwrap_or("this row");
        Self {
            title: None,
            reason: format!("Can't move {named} there"),
        }
    }
}

fn position(
    rows: &[Row],
    id: &RowId,
) -> Option<usize> {
    rows.iter().position(|row| &row.id == id)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    fn rows() -> Vec<Row> {
        let row = |id: &str, depth| Row::new(id, RowKind::Chat, depth, id);
        let mut rows = vec![row("app", 0), row("thread", 1), row("other", 0)];
        rows[0].owned_root = true;
        rows[1].owner = Some("git".into());
        rows[2].owned_root = true;
        rows
    }

    #[test]
    fn a_drop_into_another_repo_says_where_a_row_stays() {
        let stays = DropRefusal {
            title: Some("Move"),
            reason: OTHER_HOME.to_owned(),
        };
        let cases = [("other", Some(stays)), ("app", None), ("thread", None)];
        for (target, wanted) in cases {
            let pair = (&RowId::from("thread"), &RowId::from(target));
            assert_eq!(DropRefusal::over(&rows(), pair), wanted, "{target}");
        }
    }

    fn refused_under(label: &str) -> Option<DropRefusal> {
        let rows = [
            Row::new("lead", RowKind::Chat, 0, label),
            Row::new("sub", RowKind::Chat, 1, "Sub"),
        ];
        DropRefusal::over(&rows, (&RowId::from("lead"), &RowId::from("sub")))
    }

    #[test]
    fn a_row_that_cannot_go_there_is_named() {
        let cases = [
            ("Lead", "Can't move Lead there"),
            ("", "Can't move this row there"),
        ];
        for (label, reason) in cases {
            let refused = refused_under(label).expect("a row stays out of itself");
            assert_eq!((refused.title, refused.reason.as_str()), (None, reason));
        }
    }
}
