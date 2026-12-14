use daemonapi::Call;
use serde_json::json;

use crate::extensions::{ActionCall, ActionOrigin, ActionTarget};
use crate::live::State;
use crate::reads::host_of;

pub(crate) fn call(
    state: &State,
    (project, folder): (&str, &str),
    name: &str,
) -> Option<Call> {
    let slot = host_of(state, project)?;
    let owner = slot.store.folders.get(folder)?.owner.as_str();
    let action = slot.extensions.folder_rename(owner)?;
    let call = ActionCall {
        extension: owner.to_owned(),
        action,
        values: Some(json!({"name": name})),
        origin: ActionOrigin::User,
        target: ActionTarget::default(),
        operation: None,
        consent: None,
        resume_consent: None,
    };
    Some(call.call())
}
