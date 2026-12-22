use sidebar::{OperationId, OperationPhase, SpaceOperation};

use crate::model::live::Entities;
use crate::model::live::OperationRecord;
use crate::model::sidebar::rows::spaces::pending::{THREAD_CREATE, phase_of};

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

pub(crate) fn has_failed(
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
