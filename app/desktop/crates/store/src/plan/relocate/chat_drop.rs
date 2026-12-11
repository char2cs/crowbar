use daemonapi::{Call, Route};
use serde_json::json;

use crate::live::{PlanError, State};
use crate::plan::Plan;
use crate::plan::relocate::slot::Slot;
use crate::reads::host_of;
use crate::rows::target::Target;

pub(super) fn plan(
    state: &State,
    moved: &Target,
    slot: &Slot,
) -> Result<Plan, PlanError> {
    let held = host_of(state, &moved.project).ok_or(PlanError::SpaceNotLoaded)?;
    let body = json!({"parentId": slot.parent, "index": slot.index});
    let path = format!("{}/placement", Route::thread(&moved.project, moved.chat()?));
    Ok(Plan::of(&held.spec.id, vec![Call::patch(path).json(body)]))
}
