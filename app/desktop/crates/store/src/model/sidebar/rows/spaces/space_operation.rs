use sidebar::{OperationId, OperationPhase, SpaceOperation};

use crate::model::live::Entities;
use crate::model::live::OperationRecord;

const DRAWN_KINDS: [&str; 3] = ["chat.create", "branch.create", "branch.import"];
const RUNNING: &str = "running";
const FAILED: &str = "failed";
const NOT_SAID: &str = "the daemon did not say why";

pub(crate) fn of(
    store: &Entities,
    project: &str,
) -> Option<SpaceOperation> {
    store
        .operations
        .values()
        .filter(|op| op.project_id == project && is_space_level(op))
        .find_map(operation)
}

fn is_space_level(op: &OperationRecord) -> bool {
    let drawn_on_a_row = DRAWN_KINDS.contains(&op.kind.as_str()) || !op.subject.id.is_empty();
    !op.dismissed && !drawn_on_a_row
}

fn operation(op: &OperationRecord) -> Option<SpaceOperation> {
    let phase = match op.state.as_str() {
        RUNNING => OperationPhase::Running,
        FAILED => OperationPhase::Failed {
            reason: failure_reason(op),
        },
        _ => return None,
    };
    let id = OperationId::from(op.id.as_str());
    Some(SpaceOperation::new(id, op.label.clone(), phase))
}

fn failure_reason(op: &OperationRecord) -> String {
    op.error
        .as_ref()
        .map_or_else(|| NOT_SAID.to_owned(), |problem| problem.message.clone())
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
        json!({"id": "op", "kind": kind, "state": state, "projectId": "p", "label": "Import a repo"})
    }

    #[test]
    fn a_space_action_shows_while_it_runs_and_with_its_reason_once_it_fails() {
        let running = of(&store_with(&[op("git.import", "running")]), "p").unwrap();
        assert_eq!(running.operation.phase, OperationPhase::Running);
        assert_eq!(running.operation.label, "Import a repo");
        assert_eq!(running.id, OperationId::from("op"));
        let mut failed = op("git.import", "failed");
        failed["error"] = json!({"code": "x", "message": "not a repository"});
        let failed = of(&store_with(&[failed]), "p").unwrap();
        let reason = "not a repository".to_owned();
        assert_eq!(failed.operation.phase, OperationPhase::Failed { reason });
    }

    #[test]
    fn what_a_row_already_shows_or_what_is_over_or_elsewhere_is_not_a_space_line() {
        let mut on_a_folder = op("git.lock", "running");
        on_a_folder["subject"] = json!({"kind": "folder", "id": "f"});
        let mut dismissed = op("git.import", "failed");
        dismissed["dismissed"] = json!(true);
        let cases = [
            ("a thread create", op("chat.create", "running")),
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
