use crate::live::held::Follower;
use crate::live::plan_error::PlanError;
use crate::live::state::State;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct FileTarget {
    pub(crate) host: String,
    pub(crate) chat: String,
    pub(crate) workspace: String,
}

pub(crate) fn of(
    state: &State,
    follower: Follower,
) -> Result<FileTarget, PlanError> {
    let chat = state
        .panels
        .chat_of(follower)
        .ok_or(PlanError::NoWorkspaceToChange)?;
    of_chat(state, chat)
}

pub(crate) fn of_chat(
    state: &State,
    chat: &str,
) -> Result<FileTarget, PlanError> {
    let slot = state
        .hosts
        .iter()
        .find(|slot| slot.store.chats.get(chat).is_some())
        .ok_or(PlanError::WorkspaceNotLoaded)?;
    let workspace = slot
        .store
        .chats
        .get(chat)
        .map_or_default(|record| record.workspace_id.clone());
    Ok(FileTarget {
        host: slot.spec.id.clone(),
        chat: chat.to_owned(),
        workspace,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn the_target_is_the_followed_chat_with_its_workspace_and_host() {
        let (mut state, _) = state();
        assert!(of(&state, Follower::MAIN).is_err(), "nothing followed");
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let target = of(&state, Follower::MAIN).unwrap();
        assert_eq!(
            (
                target.host.as_str(),
                target.chat.as_str(),
                target.workspace.as_str()
            ),
            ("local", "hc", "hw")
        );
    }
}
