use daemonapi::{Call, Route};
use sidebar::OperationId;

use crate::model::live::HostSlot;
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
    let (slot, record) = holder(state, operation)?;
    let call = retry_of(record).idempotent(&daemonapi::Uuid::random().to_string());
    let intent = Intent::OperationRetried {
        operation: record.id.clone(),
    };
    Ok(Plan::of(&slot.spec.id, vec![call]).intending(intent))
}

pub(crate) fn cancel_operation(
    state: &State,
    operation: &OperationId,
) -> Result<Plan, PlanError> {
    let (slot, record) = holder(state, operation)?;
    let call = Call::post(Route::operation_cancel(&record.id));
    let intent = Intent::OperationCancelled {
        operation: record.id.clone(),
    };
    Ok(Plan::of(&slot.spec.id, vec![call]).intending(intent))
}

fn holder<'a>(
    state: &'a State,
    operation: &OperationId,
) -> Result<(&'a HostSlot, &'a OperationRecord), PlanError> {
    state
        .hosts
        .iter()
        .find_map(|slot| {
            let record = slot.store.operations.get(operation.as_str());
            record.map(|record| (slot, record))
        })
        .ok_or(PlanError::SpaceNotLoaded)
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

    #[test]
    fn cancelling_an_operation_posts_to_it_on_the_host_that_holds_it() {
        let data = json!({"id": "op", "kind": "thread.create", "state": "running", "spaceId": "p"});
        let state = held(data);
        let plan = cancel_operation(&state, &OperationId::from("op")).unwrap();
        let call = &plan.calls[0];
        assert_eq!(
            (plan.host.as_str(), call.method, call.path.as_str()),
            ("local", "POST", "/v1/operations/op/cancel")
        );
        let ghost = OperationId::from("ghost");
        let cancel = cancel_operation(&state, &ghost).unwrap_err();
        let retry = retry_operation(&state, &ghost).unwrap_err();
        assert_eq!(cancel.to_string(), retry.to_string());
    }
}
