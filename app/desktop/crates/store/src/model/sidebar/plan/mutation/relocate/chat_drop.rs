use daemonapi::{Call, Route};
use serde_json::json;

use crate::model::live::{Intent, Placing, PlanError, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::rows::spaces::target::Target;

pub(super) fn plan(
    state: &State,
    moved: &Target,
    slot: &Slot,
) -> Result<Plan, PlanError> {
    let held = host_of(state, &moved.project).ok_or(PlanError::SpaceNotLoaded)?;
    let body = json!({
        "parentId": slot.parent,
        "index": slot.index,
        "requestId": daemonapi::Uuid::random().to_string(),
    });
    let thread = moved.chat()?;
    let path = format!("{}/placement", Route::thread(&moved.project, thread));
    let placing = Placing {
        row: thread.to_owned(),
        under: slot.parent.clone(),
        parent: slot.parent.clone(),
        index: slot.index,
    };
    let intent = Intent::ThreadPlaced {
        thread: thread.to_owned(),
        placing,
    };
    Ok(Plan::of(&held.spec.id, vec![Call::patch(path).json(body)]).intending(intent))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::sidebar::rows::spaces::target::resolve;
    use crate::test_support::state;

    #[test]
    fn a_thread_drop_patches_its_placement_in_its_space() {
        let (state, _) = state();
        let moved = resolve(&state, "t").unwrap();
        let slot = Slot {
            parent: "f".into(),
            from: String::new(),
            index: 2,
        };
        let plan = plan(&state, &moved, &slot).unwrap();
        let call = &plan.calls[0];
        assert_eq!(call.path, "/v1/spaces/p/threads/t/placement");
        let body = call.body.clone().unwrap();
        assert_eq!(
            (&body["parentId"], &body["index"]),
            (&json!("f"), &json!(2))
        );
        assert!(body["requestId"].as_str().is_some_and(|id| !id.is_empty()));
    }
}
