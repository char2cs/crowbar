use std::hash::{DefaultHasher, Hash, Hasher};
use std::path::PathBuf;

use sidebar::{Command, Focus, FolderPhase};

use crate::model::live::ChatPanel;
use crate::model::live::Follower;
use crate::model::live::Following;
use crate::model::live::HostSlot;
use crate::model::live::State;
use crate::model::live::folder_setup::{self, FolderSetup};
use crate::model::live::owner_slot;
use crate::model::live::thread_folder::root_of;
use crate::slots::{OwnerOrder, SlotStore};

pub(crate) fn host_of_followed(
    state: &State,
    follower: Follower,
) -> Option<&HostSlot> {
    owner_slot::of(state, state.panels.chat_of(follower)?)
}

pub(crate) type FollowedDecorations<'a> = (&'a SlotStore, &'a str, PathBuf, OwnerOrder);

pub(crate) fn followed_decorations(
    state: &State,
    follower: Follower,
) -> Option<FollowedDecorations<'_>> {
    let slot = host_of_followed(state, follower)?;
    let chat = state.panels.chat_of(follower)?;
    let thread = slot.store.threads.get(chat)?;
    let root = root_of(&slot.store, chat)?;
    let entries = slot.extensions.entries();
    let order = OwnerOrder::of(entries.iter().map(|entry| entry.id.as_str()));
    Some((&slot.slots, thread.space_id.as_str(), root, order))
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
    followed_owner(state, follower).hash(&mut hasher);
    hasher.finish()
}

pub(crate) fn followed_thread(
    state: &State,
    follower: Follower,
) -> &str {
    let followed = state.panels.chat_of(follower);
    let thread = followed.and_then(owner_slot::thread_of).unwrap_or_default();
    host_of_followed(state, follower).map_or("", |_| thread)
}

pub(crate) fn followed_owner(
    state: &State,
    follower: Follower,
) -> &str {
    let owner = state.panels.chat_of(follower).unwrap_or_default();
    host_of_followed(state, follower).map_or("", |_| owner)
}

pub(crate) fn focus_of(
    state: &State,
    chat: &str,
) -> Focus {
    match owner_slot::of(state, chat) {
        None => Focus::Nothing,
        Some(_) => Focus::Workspace,
    }
}

pub(crate) fn root(
    state: &State,
    follower: Follower,
) -> Option<String> {
    crate::model::live::workspace_root::of(state, follower)
        .map(|path| path.to_string_lossy().into_owned())
}

pub(crate) fn phase(
    state: &State,
    follower: Follower,
) -> FolderPhase {
    let Some(host) = host_of_followed(state, follower) else {
        return FolderPhase::NoFolder;
    };
    let chat = followed_thread(state, follower);
    if folder_setup::of(&host.store, chat) == FolderSetup::Failed {
        return FolderPhase::Unreadable;
    }
    let panel = state.panels.panel(follower);
    if panel.is_some_and(ChatPanel::listing_root) {
        return FolderPhase::Loading;
    }
    if panel.is_some_and(ChatPanel::root_unreadable) {
        return FolderPhase::Unreadable;
    }
    FolderPhase::Listed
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
    use crate::model::live::FolderRecord;
    use crate::test_support::state;

    fn folder_at_root() -> FolderRecord {
        serde_json::from_value(json!({"id": "w", "forThread": "hc", "path": "/w"})).unwrap()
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
    fn a_followed_thread_gives_the_workspace_focus_and_an_unknown_one_nothing() {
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
    fn the_menu_reads_the_followed_threads_root_and_host() {
        let (mut state, _) = state();
        let main = Follower::MAIN;
        assert_eq!((root(&state, main), local(&state, main)), (None, true));
        state.panels.follow(main, Some("hc".into()));
        state.hosts[0].store.folders.put("w", 99, folder_at_root());
        assert_eq!(
            (root(&state, main), local(&state, main)),
            (Some("/w".to_owned()), true)
        );
        state.hosts[0].spec.endpoint = Some("far:1".into());
        assert!(!local(&state, main));
    }
}
