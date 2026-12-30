use std::path::PathBuf;

use daemonapi::IdeOwner;

use crate::model::live::held::Follower;
use crate::model::live::state::State;
use crate::model::live::state::lookup::owner_slot;
use crate::model::live::state::lookup::thread_folder::{root_of, row_root};

pub(crate) fn of(
    state: &State,
    follower: Follower,
) -> Option<PathBuf> {
    let chat_id = state.panels.chat_of(follower)?;
    let remote = owner_slot::of(state, chat_id)?.spec.endpoint.is_some();
    if remote {
        return None;
    }
    of_chat(state, chat_id)
}

pub(crate) fn of_chat(
    state: &State,
    owner: &str,
) -> Option<PathBuf> {
    let store = &owner_slot::of(state, owner)?.store;
    match IdeOwner::parse(owner) {
        IdeOwner::Thread(thread) => root_of(store, &thread),
        IdeOwner::Row { folder, .. } => row_root(store, &folder),
    }
}

pub(crate) fn remote_host_of(
    state: &State,
    owner: &str,
) -> Option<String> {
    let slot = owner_slot::of(state, owner)?;
    slot.spec.endpoint.as_ref().map(|_| slot.spec.name.clone())
}

pub(crate) fn host_id_of(
    state: &State,
    owner: &str,
) -> Option<String> {
    owner_slot::of(state, owner).map(|slot| slot.spec.id.clone())
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::model::live::held::SpaceRecord;
    use crate::test_support::{seed_row, state};

    fn worktree(
        state: &mut State,
        path: &str,
    ) {
        let folder = json!({"id": "w", "forThread": "hc", "path": path});
        state.hosts[0]
            .store
            .folders
            .put("w", 99, serde_json::from_value(folder).unwrap());
    }

    #[test]
    fn the_root_is_the_followed_threads_folder_else_its_space_folder() {
        let (mut state, _) = state();
        assert_eq!(of(&state, Follower::MAIN), None, "no chat is followed");
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        assert_eq!(
            of(&state, Follower::MAIN),
            Some(PathBuf::from("/home/demo"))
        );
        worktree(&mut state, "/work/tree");
        assert_eq!(
            of(&state, Follower::MAIN),
            Some(PathBuf::from("/work/tree"))
        );
        let space = SpaceRecord {
            id: "p".into(),
            ..SpaceRecord::default()
        };
        worktree(&mut state, "");
        state.hosts[0].store.spaces.put("p", 100, space);
        assert_eq!(of(&state, Follower::MAIN), None, "nothing names a folder");
    }

    #[test]
    fn a_row_works_in_its_own_directory_else_in_its_spaces_and_only_in_its_own_space() {
        let (mut state, _) = state();
        seed_row(&mut state, ("r", "/work/row"));
        seed_row(&mut state, ("bare", ""));
        let cases = [
            ("row:p:r", Some("/work/row"), Some("local")),
            ("row:p:bare", Some("/home/demo"), Some("local")),
            ("row:other:r", None, None),
            ("row:p:gone", None, None),
        ];
        for (owner, root, host) in cases {
            assert_eq!(of_chat(&state, owner), root.map(PathBuf::from), "{owner}");
            assert_eq!(host_id_of(&state, owner).as_deref(), host, "{owner}");
        }
    }

    #[test]
    fn a_chat_on_another_computer_has_no_root_here_but_keeps_its_own_and_names_its_host() {
        let (mut state, _) = state();
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        worktree(&mut state, "/far/tree");
        assert_eq!(remote_host_of(&state, "hc"), None, "this computer");
        assert_eq!(host_id_of(&state, "hc").as_deref(), Some("local"));
        state.hosts[0].spec.endpoint = Some("far:1".into());
        assert_eq!(
            of(&state, Follower::MAIN),
            None,
            "not a folder of this computer"
        );
        assert_eq!(of_chat(&state, "hc"), Some(PathBuf::from("/far/tree")));
        let name = state.hosts[0].spec.name.clone();
        assert_eq!(remote_host_of(&state, "hc"), Some(name));
        assert_eq!(of_chat(&state, "gone"), None);
    }
}
