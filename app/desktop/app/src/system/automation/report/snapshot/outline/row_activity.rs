use serde::Serialize;
use sidebar::{Activity, OperationPhase, Row};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub(super) enum RowActivity {
    Working,
    Idle,
    Waiting,
    Failed,
}

impl RowActivity {
    pub(super) fn of(row: &Row) -> Self {
        let phase = row.operation.as_ref().map(|operation| &operation.phase);
        match (phase, row.activity) {
            (Some(OperationPhase::Failed { .. }), _) => Self::Failed,
            (_, Activity::Working) => Self::Working,
            (Some(OperationPhase::Running), Activity::Idle) => Self::Waiting,
            (None, Activity::Idle) => Self::Idle,
        }
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Operation, RowKind};

    use super::*;

    fn operation(phase: OperationPhase) -> Operation {
        Operation {
            label: "Merging".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        }
    }

    fn row(
        activity: Activity,
        phase: Option<OperationPhase>,
    ) -> Row {
        Row {
            activity,
            operation: phase.map(operation),
            ..Row::new("c1", RowKind::Chat, 1, "Fix")
        }
    }

    #[test]
    fn a_row_is_failed_working_waiting_or_idle_by_its_model() {
        let failed = || OperationPhase::Failed {
            reason: "conflict".into(),
        };
        let running = || OperationPhase::Running;
        let cases = [
            (Activity::Idle, None, RowActivity::Idle),
            (Activity::Working, None, RowActivity::Working),
            (Activity::Idle, Some(running()), RowActivity::Waiting),
            (Activity::Working, Some(running()), RowActivity::Working),
            (Activity::Working, Some(failed()), RowActivity::Failed),
            (Activity::Idle, Some(failed()), RowActivity::Failed),
        ];
        for (activity, phase, expected) in cases {
            let described = format!("{activity:?} {phase:?}");
            assert_eq!(
                RowActivity::of(&row(activity, phase)),
                expected,
                "{described}"
            );
        }
    }

    #[test]
    fn activities_serialise_in_lowercase() {
        let text = serde_json::to_string(&[RowActivity::Working, RowActivity::Failed]).unwrap();
        assert_eq!(text, r#"["working","failed"]"#);
    }
}
