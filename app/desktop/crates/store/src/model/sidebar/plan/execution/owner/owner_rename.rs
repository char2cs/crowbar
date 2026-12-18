use daemonapi::Call;
use serde_json::json;

use crate::extensions::{ActionCall, ActionOrigin, ActionTarget};
use crate::model::live::State;
use crate::model::sidebar::reads::host_of;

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

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::git_owned_state;

    #[tokio::test]
    async fn a_folder_is_renamed_by_its_owner_only_once_the_owner_is_connected() {
        let (state, extensions) = git_owned_state();
        assert!(call(&state, ("p", "f"), "new").is_none());
        extensions.connect().await.unwrap();
        let handed = call(&state, ("p", "f"), "new").unwrap();
        assert_eq!(handed.path, "/v1/ext/git/action");
        let wanted = json!({"id": "git.rename", "origin": "user", "values": {"name": "new"}});
        assert_eq!(handed.body, Some(wanted));
        assert!(call(&state, ("p", "ghost"), "new").is_none());
        assert!(call(&state, ("gone", "f"), "new").is_none());
    }
}
