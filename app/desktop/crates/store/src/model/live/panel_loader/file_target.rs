use crate::model::live::results::plan_error::PlanError;
use crate::model::live::state::State;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct FileTarget {
    pub(crate) host: String,
    pub(crate) chat: String,
}

pub(crate) fn of(state: &State) -> Result<FileTarget, PlanError> {
    let chat = state
        .panels
        .chat
        .clone()
        .ok_or(PlanError::NoWorkspaceToChange)?;
    let slot = state
        .hosts
        .iter()
        .find(|slot| slot.store.threads.get(&chat).is_some())
        .ok_or(PlanError::WorkspaceNotLoaded)?;
    Ok(FileTarget {
        host: slot.spec.id.clone(),
        chat,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn the_target_is_the_followed_thread_and_its_host() {
        let (mut state, _) = state();
        assert!(of(&state).is_err(), "nothing followed");
        state.panels.follow(Some("hc".into()));
        let target = of(&state).unwrap();
        assert_eq!(
            (target.host.as_str(), target.chat.as_str()),
            ("local", "hc")
        );
    }
}
