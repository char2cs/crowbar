use std::hash::{DefaultHasher, Hash, Hasher};

use sidebar::{Command, Focus, FolderPhase};

use crate::model::live::HostSlot;
use crate::model::live::State;
use crate::model::live::WorkspaceRecord;
use crate::slots::SlotStore;

pub(crate) fn host_of_followed(state: &State) -> Option<&HostSlot> {
    let chat = state.panels.chat.as_deref()?;
    state
        .hosts
        .iter()
        .find(|slot| slot.store.chats.get(chat).is_some())
}

pub(crate) fn followed_workspace(state: &State) -> Option<&WorkspaceRecord> {
    let slot = host_of_followed(state)?;
    let chat = slot.store.chats.get(state.panels.chat.as_deref()?)?;
    slot.store.workspaces.get(&chat.workspace_id)
}

pub(crate) fn followed_decorations(state: &State) -> Option<(&SlotStore, &str)> {
    let slot = host_of_followed(state)?;
    let chat = slot.store.chats.get(state.panels.chat.as_deref()?)?;
    Some((&slot.slots, chat.project_id.as_str()))
}

pub(crate) fn panel_stamp(state: &State) -> u64 {
    let mut hasher = DefaultHasher::new();
    state.panels.version().hash(&mut hasher);
    followed_workspace_id(state).hash(&mut hasher);
    hasher.finish()
}

pub(crate) fn followed_workspace_id(state: &State) -> &str {
    followed_workspace(state).map_or("", |workspace| workspace.id.as_str())
}

pub(crate) fn focus_of(
    state: &State,
    chat: &str,
) -> Focus {
    let record = state
        .hosts
        .iter()
        .find_map(|slot| slot.store.chats.get(chat));
    match record {
        None => Focus::Nothing,
        Some(_) => Focus::Workspace,
    }
}

pub(crate) fn root(state: &State) -> Option<String> {
    crate::model::live::workspace_root::of(state).map(|path| path.to_string_lossy().into_owned())
}

pub(crate) fn phase(state: &State) -> FolderPhase {
    if followed_workspace(state).is_none() {
        return FolderPhase::NoFolder;
    }
    if state.panels.listing_root() {
        return FolderPhase::Loading;
    }
    FolderPhase::Listed
}

pub(crate) fn local(state: &State) -> bool {
    host_of_followed(state).is_none_or(|slot| slot.spec.endpoint.is_none())
}

pub(crate) fn shown(command: &Command) -> bool {
    !matches!(
        command,
        Command::GenerateImage { .. } | Command::RemoveFolderFromWorkspace { .. }
    )
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    fn workspace_at_root() -> WorkspaceRecord {
        serde_json::from_value(json!({"id": "hw", "localPath": "/w"})).unwrap()
    }

    #[test]
    fn every_entry_is_offered_but_the_ones_without_a_daemon_route() {
        let image = Command::GenerateImage { path: "a".into() };
        let remove = Command::RemoveFolderFromWorkspace { path: "a".into() };
        let upload = Command::UploadFile { path: "a".into() };
        assert_eq!((shown(&image), shown(&remove)), (false, false));
        assert!(shown(&upload));
    }

    #[test]
    fn a_followed_chat_gives_the_workspace_focus_and_an_unknown_one_nothing() {
        let (state, _) = state();
        let cases = [
            ("bo", Focus::Workspace),
            ("hc", Focus::Workspace),
            ("unknown", Focus::Nothing),
        ];
        for (chat, expected) in cases {
            assert_eq!(focus_of(&state, chat), expected, "{chat}");
        }
    }

    #[test]
    fn the_menu_reads_the_followed_workspaces_root_and_host() {
        let (mut state, _) = state();
        assert_eq!((root(&state), local(&state)), (None, true));
        state.panels.follow(Some("hc".into()));
        state.hosts[0]
            .store
            .workspaces
            .put("hw", 99, workspace_at_root());
        assert_eq!((root(&state), local(&state)), (Some("/w".to_owned()), true));
        state.hosts[0].spec.endpoint = Some("far:1".into());
        assert!(!local(&state));
    }
}
