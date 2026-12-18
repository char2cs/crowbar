use daemonapi::Call;
use sidebar::OperationId;

use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;

pub(crate) fn retry_operation(
    state: &State,
    operation: &OperationId,
) -> Result<Plan, PlanError> {
    let host = state
        .hosts
        .iter()
        .find(|slot| slot.store.operations.get(operation.as_str()).is_some())
        .map(|slot| slot.spec.id.clone())
        .ok_or(PlanError::SpaceNotLoaded)?;
    let path = format!("/v1/operations/{}/retry", operation.as_str());
    let call = Call::post(path).idempotent(&daemonapi::Uuid::random().to_string());
    Ok(Plan::of(&host, vec![call]))
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    fn sent(plan: &Plan) -> (&str, &str) {
        (plan.calls[0].method, plan.calls[0].path.as_str())
    }

    #[test]
    fn retrying_an_operation_posts_its_retry_route_on_the_host_that_holds_it() {
        let (mut state, _) = state();
        state.apply(
            "local",
            daemonapi::Frame::Entity {
                scope: "spaces".into(),
                kind: "operation".into(),
                id: "op".into(),
                v: 1,
                data: Some(
                    json!({"id": "op", "kind": "git.import", "state": "failed", "projectId": "p"}),
                ),
                gone: false,
            },
        );
        let plan = retry_operation(&state, &OperationId::from("op")).unwrap();
        assert_eq!(sent(&plan), ("POST", "/v1/operations/op/retry"));
        assert!(retry_operation(&state, &OperationId::from("ghost")).is_err());
    }
}
