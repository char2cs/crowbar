use std::hash::{DefaultHasher, Hash, Hasher};

use sidebar::{Command, Focus, FolderPhase};

use crate::live::ChatPanel;
use crate::live::Follower;
use crate::live::Following;
use crate::live::HostSlot;
use crate::live::State;
use crate::live::WorkspaceRecord;

const LOCKED: &str = "locked";

fn host_of_followed(
    state: &State,
    follower: Follower,
) -> Option<&HostSlot> {
    let chat = state.panels.chat_of(follower)?;
    state
        .hosts
        .iter()
        .find(|slot| slot.store.chats.get(chat).is_some())
}

pub(crate) fn followed_workspace(
    state: &State,
    follower: Follower,
) -> Option<&WorkspaceRecord> {
    let slot = host_of_followed(state, follower)?;
    let chat = slot.store.chats.get(state.panels.chat_of(follower)?)?;
    slot.store.workspaces.get(&chat.workspace_id)
}

pub(crate) fn panel_stamp(
    state: &State,
    follower: Follower,
) -> u64 {
    let mut hasher = DefaultHasher::new();
    let following = state.panels.following(follower);
    following.map(Following::version).hash(&mut hasher);
    let panel = state.panels.panel(follower);
    panel.map(ChatPanel::version).hash(&mut hasher);
    followed_workspace_id(state, follower).hash(&mut hasher);
    hasher.finish()
}

pub(crate) fn followed_workspace_id(
    state: &State,
    follower: Follower,
) -> &str {
    followed_workspace(state, follower).map_or("", |workspace| workspace.id.as_str())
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

pub(crate) fn root(
    state: &State,
    follower: Follower,
) -> Option<String> {
    crate::live::workspace_root::of(state, follower).map(|path| path.to_string_lossy().into_owned())
}

pub(crate) fn phase(
    state: &State,
    follower: Follower,
) -> FolderPhase {
    if followed_workspace(state, follower).is_none() {
        return FolderPhase::NoFolder;
    }
    if state
        .panels
        .panel(follower)
        .is_some_and(ChatPanel::listing_root)
    {
        return FolderPhase::Loading;
    }
    FolderPhase::Listed
}

pub(crate) fn locked(
    state: &State,
    follower: Follower,
) -> bool {
    followed_workspace(state, follower).is_some_and(|workspace| workspace.status == LOCKED)
}

pub(crate) fn local(
    state: &State,
    follower: Follower,
) -> bool {
    host_of_followed(state, follower).is_none_or(|slot| slot.spec.endpoint.is_none())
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

    fn locked_workspace() -> WorkspaceRecord {
        serde_json::from_value(json!({"id": "hw", "status": "locked", "localPath": "/w"})).unwrap()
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
        let main = Follower::MAIN;
        assert_eq!(
            (
                root(&state, main),
                locked(&state, main),
                local(&state, main)
            ),
            (None, false, true)
        );
        state.panels.follow(main, Some("hc".into()));
        state.hosts[0]
            .store
            .workspaces
            .put("hw", 99, locked_workspace());
        assert_eq!(
            (
                root(&state, main),
                locked(&state, main),
                local(&state, main)
            ),
            (Some("/w".to_owned()), true, true)
        );
        state.hosts[0].spec.endpoint = Some("far:1".into());
        assert!(!local(&state, main));
    }
}
