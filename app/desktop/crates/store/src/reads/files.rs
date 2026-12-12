use std::hash::{DefaultHasher, Hash, Hasher};

use sidebar::{Command, Focus, FolderPhase};

use crate::live::HostSlot;
use crate::live::State;
use crate::live::WorkspaceRecord;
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

pub(crate) fn workspace_of_chat(
    state: &State,
    chat: &str,
) -> Option<String> {
    state
        .hosts
        .iter()
        .find_map(|slot| slot.store.chats.get(chat))
        .map(|record| record.workspace_id.clone())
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
        Some(chat) if chat.repo_id.is_empty() => Focus::Workspace,
        Some(_) => Focus::Repository,
    }
}

pub(crate) fn root(state: &State) -> Option<String> {
    crate::live::workspace_root::of(state).map(|path| path.to_string_lossy().into_owned())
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

pub(crate) fn locked(state: &State) -> bool {
    let chat = state.panels.chat.as_deref();
    chat.is_some_and(|chat| crate::reads::read_only::of(state, chat).is_some())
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
    fn a_chat_is_a_repository_only_when_its_workspace_has_one() {
        let (state, _) = state();
        let cases = [
            ("bo", Focus::Repository),
            ("hc", Focus::Workspace),
            ("unknown", Focus::Nothing),
        ];
        for (chat, expected) in cases {
            assert_eq!(focus_of(&state, chat), expected, "{chat}");
        }
    }

    #[test]
    fn the_menu_reads_the_followed_workspaces_root_lock_and_host() {
        let (mut state, _) = state();
        assert_eq!(
            (root(&state), locked(&state), local(&state)),
            (None, false, true)
        );
        state.panels.follow(Some("hc".into()));
        state.hosts[0]
            .store
            .workspaces
            .put("hw", 99, workspace_at_root());
        assert_eq!(
            (root(&state), locked(&state), local(&state)),
            (Some("/w".to_owned()), false, true)
        );
        let denied =
            json!({"id": "f", "owner": "ext", "writeDeny": {"denied": true, "reason": "r"}});
        let placed = json!({"thread": "hc", "folderId": "f"});
        let hosted = &mut state.hosts[0].store;
        hosted
            .folders
            .put("f", 1, serde_json::from_value(denied).unwrap());
        hosted
            .threads
            .put("hc", 1, serde_json::from_value(placed).unwrap());
        assert_eq!(
            (root(&state), locked(&state), local(&state)),
            (Some("/w".to_owned()), true, true)
        );
        state.hosts[0].spec.endpoint = Some("far:1".into());
        assert!(!local(&state));
    }
}
