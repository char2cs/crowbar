use std::hash::{DefaultHasher, Hash, Hasher};
use std::path::PathBuf;

use sidebar::{Command, Focus, FolderPhase};

use crate::model::live::HostSlot;
use crate::model::live::State;
use crate::model::live::thread_folder::root_of;
use crate::slots::{OwnerOrder, SlotStore};

pub(crate) fn host_of_followed(state: &State) -> Option<&HostSlot> {
    let chat = state.panels.chat.as_deref()?;
    state
        .hosts
        .iter()
        .find(|slot| slot.store.threads.get(chat).is_some())
}

pub(crate) type FollowedDecorations<'a> = (&'a SlotStore, &'a str, PathBuf, OwnerOrder);

pub(crate) fn followed_decorations(state: &State) -> Option<FollowedDecorations<'_>> {
    let slot = host_of_followed(state)?;
    let chat = state.panels.chat.as_deref()?;
    let thread = slot.store.threads.get(chat)?;
    let root = root_of(&slot.store, chat)?;
    let entries = slot.extensions.entries();
    let order = OwnerOrder::of(entries.iter().map(|entry| entry.id.as_str()));
    Some((&slot.slots, thread.space_id.as_str(), root, order))
}

pub(crate) fn panel_stamp(state: &State) -> u64 {
    let mut hasher = DefaultHasher::new();
    state.panels.version().hash(&mut hasher);
    followed_thread(state).hash(&mut hasher);
    hasher.finish()
}

pub(crate) fn followed_thread(state: &State) -> &str {
    let chat = state.panels.chat.as_deref().unwrap_or_default();
    host_of_followed(state).map_or("", |_| chat)
}

pub(crate) fn focus_of(
    state: &State,
    chat: &str,
) -> Focus {
    let record = state
        .hosts
        .iter()
        .find_map(|slot| slot.store.threads.get(chat));

    match record {
        None => Focus::Nothing,
        Some(_) => Focus::Workspace,
    }
}

pub(crate) fn root(state: &State) -> Option<String> {
    crate::model::live::workspace_root::of(state).map(|path| path.to_string_lossy().into_owned())
}

pub(crate) fn phase(state: &State) -> FolderPhase {
    if host_of_followed(state).is_none() {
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
        assert_eq!((root(&state), local(&state)), (None, true));
        state.panels.follow(Some("hc".into()));
        state.hosts[0].store.folders.put("w", 99, folder_at_root());
        assert_eq!((root(&state), local(&state)), (Some("/w".to_owned()), true));
        state.hosts[0].spec.endpoint = Some("far:1".into());
        assert!(!local(&state));
    }
}
