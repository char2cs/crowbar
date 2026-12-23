use sidebar::{OperationId, OperationPhase, Row, SpaceOperation};

use crate::model::live::Entities;
use crate::model::live::HostSlot;
use crate::model::live::OperationRecord;
use crate::model::live::State;
use crate::model::sidebar::rows::spaces::pending::{self, SPACE_DELETE, THREAD_CREATE, phase_of};

pub(crate) fn of(
    store: &Entities,
    project: &str,
) -> Option<SpaceOperation> {
    store
        .operations
        .values()
        .filter(|op| op.space_id == project && is_space_level(op))
        .find_map(operation)
}

pub(crate) fn dismissed_by<'a>(
    state: &'a State,
    row: &str,
) -> Option<(&'a HostSlot, String)> {
    state
        .hosts
        .iter()
        .find_map(|slot| operation_of(state, slot, row).map(|operation| (slot, operation)))
}

pub(crate) fn offer_dismissals(
    state: &State,
    rows: &mut [Row],
) {
    for row in rows {
        offer_dismissal(state, row);
    }
}

fn offer_dismissal(
    state: &State,
    row: &mut Row,
) {
    let id = row.id.as_str();
    if let Some(operation) = row.operation.as_mut() {
        operation.dismissible = state.holds_row(id) || dismissed_by(state, id).is_some();
    }
}

fn operation_of(
    state: &State,
    slot: &HostSlot,
    row: &str,
) -> Option<String> {
    pending::drawn(&slot.store, &state.local_rows)
        .into_iter()
        .find(|held| held.id == row)
        .and_then(|held| held.operation)
        .or_else(|| has_failed(&slot.store, row).then(|| row.to_owned()))
}

fn has_failed(
    store: &Entities,
    operation: &str,
) -> bool {
    let held = store.operations.get(operation);
    held.filter(|op| is_space_level(op))
        .and_then(phase_of)
        .is_some_and(|phase| matches!(phase, OperationPhase::Failed { .. }))
}

fn is_space_level(op: &OperationRecord) -> bool {
    !op.dismissed && op.kind != THREAD_CREATE && op.folder_id.is_empty()
}

fn operation(op: &OperationRecord) -> Option<SpaceOperation> {
    let phase = phase_of(op)?;
    let id = OperationId::from(op.id.as_str());
    let mut shown = SpaceOperation::new(id.clone(), op.label.clone(), phase);
    shown.operation.id = Some(id);
    if op.kind != SPACE_DELETE {
        shown = shown.without_retry();
    }
    if shown.operation.phase == OperationPhase::Running {
        shown.operation.detail = op.progress.detail();
    }
    Some(shown)
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::json;

    use super::*;

    fn operation_frame(
        at: usize,
        op: &serde_json::Value,
    ) -> Frame {
        Frame::Entity {
            scope: "spaces".into(),
            kind: "operation".into(),
            id: format!("op{at}"),
            v: 1,
            data: Some(op.clone()),
            gone: false,
        }
    }

    fn store_with(ops: &[serde_json::Value]) -> Entities {
        let mut store = Entities::default();
        for (at, op) in ops.iter().enumerate() {
            store.apply(operation_frame(at, op));
        }
        store
    }

    fn op(
        kind: &str,
        state: &str,
    ) -> serde_json::Value {
        json!({"id": "op", "kind": kind, "state": state, "spaceId": "p", "label": "Import a repo"})
    }

    #[test]
    fn a_space_action_shows_while_it_runs_and_with_its_reason_once_it_fails() {
        let running = of(&store_with(&[op("git.import", "running")]), "p").unwrap();
        assert_eq!(running.operation.phase, OperationPhase::Running);
        assert_eq!(running.operation.label, "Import a repo");
        assert_eq!(running.id, OperationId::from("op"));
        assert_eq!(running.operation.id, Some(OperationId::from("op")));
        let mut failed = op("git.import", "failed");
        failed["error"] = json!({"code": "x", "message": "not a repository"});
        let failed = of(&store_with(&[failed]), "p").unwrap();
        let reason = "not a repository".to_owned();
        assert_eq!(failed.operation.phase, OperationPhase::Failed { reason });
    }

    #[test]
    fn every_state_is_shown_running_failed_or_not_at_all() {
        let failed = || OperationPhase::Failed {
            reason: "no disk".to_owned(),
        };
        let cases = [
            ("accepted", Some(OperationPhase::Running)),
            ("running", Some(OperationPhase::Running)),
            ("succeeded", None),
            ("failed", Some(failed())),
            ("lapsed", Some(failed())),
            ("cancelled", None),
        ];
        for (state, expected) in cases {
            let mut held = op("git.import", state);
            held["error"] = json!({"code": "x", "message": "no disk"});
            let shown = of(&store_with(&[held]), "p").map(|op| op.operation.phase);
            assert_eq!(shown, expected, "{state}");
        }
    }

    #[test]
    fn a_running_space_operation_says_how_far_it_is() {
        let mut held = op("git.import", "running");
        held["progress"] = json!({"text": "cloning"});
        let shown = of(&store_with(&[held]), "p").unwrap();
        assert_eq!(shown.operation.detail.as_deref(), Some("cloning"));
    }

    #[test]
    fn only_a_failed_operation_of_the_space_itself_has_failed() {
        let mut on_a_folder = op("git.lock", "failed");
        on_a_folder["folderId"] = json!("f");
        let cases = [
            (op("git.import", "failed"), true),
            (op("git.import", "running"), false),
            (on_a_folder, false),
        ];
        for (held, expected) in cases {
            let store = store_with(std::slice::from_ref(&held));
            assert_eq!(has_failed(&store, "op0"), expected, "{held}");
        }
    }

    #[test]
    fn a_failed_operation_without_a_folder_is_retried_only_if_it_deletes_the_space() {
        for (kind, retries) in [("space.delete", true), ("git.import", false)] {
            let shown = of(&store_with(&[op(kind, "failed")]), "p").unwrap();
            assert_eq!(shown.retry().is_some(), retries, "{kind}");
            assert!(shown.failed().is_some(), "{kind}");
        }
    }

    fn refused() -> OperationPhase {
        OperationPhase::Failed {
            reason: "no".into(),
        }
    }

    fn failed_row(id: &str) -> Row {
        let mut row = Row::new(id, sidebar::RowKind::Folder, 0, id);
        row.operation = Some(sidebar::Operation {
            label: "w".into(),
            phase: refused(),
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    #[test]
    fn a_failed_row_offers_dismiss_only_where_there_is_something_to_dismiss() {
        let (mut state, _) = crate::test_support::state();
        state.hosts[0]
            .store
            .apply(operation_frame(0, &op("git.import", "failed")));
        let mut rows = [failed_row("op0"), failed_row("f")];
        offer_dismissals(&state, &mut rows);
        let offered = rows.map(|row| row.operation.is_some_and(|held| held.dismissible));
        assert_eq!(offered, [true, false]);
    }

    #[test]
    fn a_space_delete_is_the_headers_own_operation() {
        let running = of(&store_with(&[op("space.delete", "running")]), "p").unwrap();
        assert_eq!(running.operation.phase, OperationPhase::Running);
    }

    #[test]
    fn what_a_row_already_shows_or_what_is_over_or_elsewhere_is_not_a_space_line() {
        let mut on_a_folder = op("git.lock", "running");
        on_a_folder["folderId"] = json!("f");
        let mut dismissed = op("git.import", "failed");
        dismissed["dismissed"] = json!(true);
        let cases = [
            ("a thread create", op("thread.create", "running")),
            ("a row's operation", on_a_folder),
            ("a dismissed one", dismissed),
            ("a finished one", op("git.import", "succeeded")),
        ];
        for (name, case) in cases {
            assert!(of(&store_with(&[case]), "p").is_none(), "{name}");
        }
        assert!(of(&store_with(&[op("git.import", "running")]), "q").is_none());
    }
}
