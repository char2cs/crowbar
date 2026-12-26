use sidebar::{Activity, Operation, OperationId, OperationPhase, Row, SpaceOperation};

use crate::model::live::HeldAction;

pub(crate) fn mark(
    rows: &mut [Row],
    actions: &[&HeldAction],
) {
    rows.iter_mut()
        .filter(|row| row.operation.as_ref().is_none_or(is_folder_failure))
        .for_each(|row| mark_row(row, actions));
}

fn is_folder_failure(operation: &Operation) -> bool {
    matches!(operation.phase, OperationPhase::Failed { .. }) && operation.id.is_none()
}

pub(crate) fn header(
    actions: &[&HeldAction],
    space: &str,
) -> Option<SpaceOperation> {
    let action = latest(actions, |held| held.row.is_none() && held.space == space)?;
    let id = OperationId::from(action.id.as_str());
    Some(SpaceOperation::new(
        id,
        action.label.clone(),
        phase_of(action),
    ))
}

fn mark_row(
    row: &mut Row,
    actions: &[&HeldAction],
) {
    let named = latest(actions, |held| held.row.as_deref() == Some(row.id.as_str()));
    let Some(action) = named else {
        return;
    };
    let phase = phase_of(action);
    if phase == OperationPhase::Running {
        row.activity = Activity::Working;
        return;
    }
    row.operation = Some(Operation {
        label: row.label.clone(),
        phase,
        id: Some(OperationId::from(action.id.as_str())),
        detail: None,
        dismissible: true,
    });
}

fn latest<'a>(
    actions: &[&'a HeldAction],
    wanted: impl Fn(&HeldAction) -> bool,
) -> Option<&'a HeldAction> {
    actions.iter().rev().copied().find(|held| wanted(held))
}

fn phase_of(action: &HeldAction) -> OperationPhase {
    let failure = action.failure.clone();
    failure.map_or(OperationPhase::Running, |reason| OperationPhase::Failed {
        reason,
    })
}

#[cfg(test)]
mod tests {
    use daemonapi::Call;
    use sidebar::RowKind;

    use super::*;

    fn held(
        row: Option<&str>,
        failure: Option<&str>,
    ) -> HeldAction {
        HeldAction {
            id: "a".into(),
            extension: "git".into(),
            space: "p".into(),
            row: row.map(str::to_owned),
            label: "Import".into(),
            call: Call::post("/v1/ext/git/action"),
            failure: failure.map(str::to_owned),
        }
    }

    fn refused_for(reason: &str) -> OperationPhase {
        OperationPhase::Failed {
            reason: reason.into(),
        }
    }

    fn marked(
        actions: &[&HeldAction],
        operation: Option<Operation>,
    ) -> (Activity, Option<OperationPhase>) {
        let mut rows = [Row::new("f", RowKind::Folder, 0, "Stuff")];
        rows[0].operation = operation;
        mark(&mut rows, actions);
        let [row] = rows;
        (row.activity, row.operation.map(|shown| shown.phase))
    }

    fn a_row_shows_its_latest_action_unless_the_daemon_already_says_something() {
        let (running, failed) = (held(Some("f"), None), held(Some("f"), Some("no")));
        let elsewhere = held(Some("g"), None);
        let refused = OperationPhase::Failed {
            reason: "no".into(),
        };
        let daemon = Operation {
            label: "Stuff".into(),
            phase: OperationPhase::Running,
            id: None,
            detail: None,
            dismissible: true,
        };
        let cases = [
            (vec![&running], None, (Activity::Working, None)),
            (vec![&failed], None, (Activity::Idle, Some(refused.clone()))),
            (
                vec![&running, &failed],
                None,
                (Activity::Idle, Some(refused)),
            ),
            (vec![&elsewhere], None, (Activity::Idle, None)),
            (
                vec![&failed],
                Some(daemon),
                (Activity::Idle, Some(OperationPhase::Running)),
            ),
        ];
        for (actions, operation, wanted) in cases {
            assert_eq!(marked(&actions, operation), wanted, "{actions:?}");
        }
    }

    fn a_refused_action_on_a_failed_folder_is_shown_over_the_folders_own_failure() {
        let failed = held(Some("f"), Some("no"));
        let folder = Operation {
            label: "Stuff".into(),
            phase: refused_for("clone"),
            id: None,
            detail: None,
            dismissible: true,
        };
        let shown = marked(&[&failed], Some(folder)).1;
        assert_eq!(shown, Some(refused_for("no")));
    }

    fn a_refused_row_action_names_the_id_it_is_retried_with() {
        let failed = held(Some("f"), Some("no"));
        let mut rows = [Row::new("f", RowKind::Folder, 0, "Stuff")];
        mark(&mut rows, &[&failed]);
        let id = rows[0]
            .operation
            .as_ref()
            .and_then(|shown| shown.id.clone());
        assert_eq!(id, Some(OperationId::from("a")));
    }

    fn a_header_shows_only_an_action_of_the_space_itself() {
        let (own, on_row) = (held(None, None), held(Some("f"), None));
        let cases = [
            (vec![&own], "p", Some("a")),
            (vec![&own], "q", None),
            (vec![&on_row], "p", None),
        ];
        for (actions, space, wanted) in cases {
            let shown = header(&actions, space);
            let id = shown.as_ref().map(|held| held.id.as_str());
            assert_eq!(id, wanted, "{space}");
        }
    }

    const CASES: [fn(); 4] = [
        a_row_shows_its_latest_action_unless_the_daemon_already_says_something,
        a_refused_action_on_a_failed_folder_is_shown_over_the_folders_own_failure,
        a_refused_row_action_names_the_id_it_is_retried_with,
        a_header_shows_only_an_action_of_the_space_itself,
    ];

    #[test]
    fn a_held_action_shows_where_it_was_run() {
        for case in CASES {
            case();
        }
    }
}
