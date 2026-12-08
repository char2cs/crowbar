use crate::live::Follower;
use crate::live::PlanError;
use crate::live::State;

pub(crate) struct OpenChat<'a> {
    pub(crate) chat: &'a str,
    pub(crate) host: &'a str,
    pub(crate) workspace: &'a str,
}

impl<'a> OpenChat<'a> {
    pub(crate) fn of((state, follower): (&'a State, Follower)) -> Result<Self, PlanError> {
        let chat = state
            .panels
            .chat_of(follower)
            .ok_or(PlanError::NoWorkspaceOpen)?;
        let (host, record) = state
            .hosts
            .iter()
            .find_map(|slot| Some((slot.spec.id.as_str(), slot.store.chats.get(chat)?)))
            .ok_or(PlanError::WorkspaceNotLoaded)?;
        let workspace = record.workspace_id.as_str();
        Ok(Self {
            chat,
            host,
            workspace,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_followed_chat_names_its_host_and_none_is_refused() {
        let (mut state, _) = state();
        assert!(OpenChat::of((&state, Follower::MAIN)).is_err());
        let window = state.panels.add();
        state.panels.follow(window, Some("hc".into()));
        assert!(OpenChat::of((&state, Follower::MAIN)).is_err(), "another's");
        let open = OpenChat::of((&state, window)).unwrap();
        assert_eq!((open.chat, open.workspace), ("hc", "hw"));
        assert_eq!(open.host, state.hosts[0].spec.id);
    }
}
