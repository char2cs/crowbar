use daemonapi::{Call, Route};
use sidebar::OperationId;

use crate::model::live::Intent;
use crate::model::live::OperationRecord;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::owner::tracked_action;
use crate::model::sidebar::rows::spaces::pending::THREAD_CREATE;

const SPACE_DELETE: &str = "space.delete";

pub(crate) fn retry_operation(
    state: &State,
    operation: &OperationId,
) -> Result<Plan, PlanError> {
    let failed = state
        .intents
        .actions()
        .find(|(_, action)| action.id == operation.as_str() && action.failure.is_some());
    if let Some((host, action)) = failed {
        return Ok(tracked_action::again(host, action));
    }
    let (slot, record) = state
        .hosts
        .iter()
        .find_map(|slot| {
            let record = slot.store.operations.get(operation.as_str());
            record.map(|record| (slot, record))
        })
        .ok_or(PlanError::SpaceNotLoaded)?;
    let call = retry_of(record).idempotent(&daemonapi::Uuid::random().to_string());
    let intent = Intent::OperationRetried {
        operation: record.id.clone(),
    };
    Ok(Plan::of(&slot.spec.id, vec![call]).intending(intent))
}

fn retry_of(record: &OperationRecord) -> Call {
    match record.kind.as_str() {
        SPACE_DELETE => Call::delete(Route::space(&record.space_id)),
        THREAD_CREATE => Call::post(Route::thread_retry(&record.space_id, &record.thread_id)),
        _ => Call::post(format!("/v1/operations/{}/retry", record.id)),
    }
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;
    use crate::test_support::state;

    fn held(data: Value) -> State {
        let (mut state, _) = state();
        state.apply(
            "local",
            daemonapi::Frame::Entity {
                scope: "operations".into(),
                kind: "operation".into(),
                id: "op".into(),
                v: 1,
                data: Some(data),
                gone: false,
            },
        );
        state
    }

    fn sent(data: Value) -> (&'static str, String) {
        let plan = retry_operation(&held(data), &OperationId::from("op")).unwrap();
        let call = &plan.calls[0];
        assert_eq!(call.headers[0].0, "idempotency-key");
        (call.method, call.path.clone())
    }

    #[test]
    fn retrying_an_operation_takes_the_route_its_kind_is_retried_by() {
        let cases = [
            (
                json!({"id": "op", "kind": "space.delete", "spaceId": "p"}),
                ("DELETE", "/v1/spaces/p"),
            ),
            (
                json!({"id": "op", "kind": "thread.create", "spaceId": "p", "threadId": "t", "folderId": "f"}),
                ("POST", "/v1/spaces/p/threads/t/retry"),
            ),
            (
                json!({"id": "op", "kind": "git.worktree-add", "spaceId": "p", "folderId": "f"}),
                ("POST", "/v1/operations/op/retry"),
            ),
        ];
        for (data, (method, path)) in cases {
            assert_eq!(sent(data.clone()), (method, path.to_owned()), "{data}");
        }
        let unknown = retry_operation(&held(json!({})), &OperationId::from("ghost"));
        assert!(unknown.is_err());
    }
}
