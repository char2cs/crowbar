use slotview::{Action, Placement};

use crate::session::{OperationPhase, Row};

const CROSSES: [&str; 2] = ["x", "x-bold"];

pub(super) fn is_failed(row: &Row) -> bool {
    row.operation
        .as_ref()
        .is_some_and(|operation| matches!(operation.phase, OperationPhase::Failed { .. }))
}

pub fn owner_discards_failure(row: &Row) -> bool {
    let unnamed = row
        .operation
        .as_ref()
        .is_some_and(|operation| operation.id.is_none());
    is_failed(row) && unnamed && !row.greyed && row.actions.iter().any(draws_x)
}

fn draws_x(action: &Action) -> bool {
    let icon = action.icon.as_deref();
    action.placement == Placement::Hover && icon.is_some_and(|icon| CROSSES.contains(&icon))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Operation, RowKind};

    fn refused() -> OperationPhase {
        OperationPhase::Failed {
            reason: "no".into(),
        }
    }

    fn failed(
        icon: &str,
        operation: Option<&str>,
    ) -> Row {
        let mut row = Row::new("r", RowKind::Folder, 1, "feature");
        let json = format!(
            r#"[{{"id":"git.discard","placement":"hover","on":"always","icon":"{icon}"}}]"#
        );
        row.actions = Action::read_all(&json).unwrap_or_default();
        row.operation = Some(Operation {
            label: "feature".into(),
            phase: refused(),
            id: operation.map(Into::into),
            detail: None,
            dismissible: true,
        });
        row
    }

    #[test]
    fn only_a_failed_row_its_owner_can_x_away_is_discarded_by_the_owner() {
        let whole = Row {
            operation: None,
            ..failed("x", None)
        };
        let cases = [
            (failed("x", None), true),
            (failed("x-bold", None), true),
            (failed("x", Some("op")), false),
            (failed("trash", None), false),
            (whole, false),
        ];
        for (row, expected) in cases {
            assert_eq!(owner_discards_failure(&row), expected);
        }
    }
}
