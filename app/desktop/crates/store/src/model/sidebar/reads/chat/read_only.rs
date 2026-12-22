use crate::model::live::thread_folder::root_folder;
use crate::model::live::{Entities, FolderRecord, State};
use crate::model::sidebar::reads::owner_of::nearest;

pub(crate) fn of(
    state: &State,
    chat: &str,
) -> Option<String> {
    state
        .hosts
        .iter()
        .find_map(|slot| denial_in(&slot.store, chat))
}

fn denial_in(
    store: &Entities,
    chat: &str,
) -> Option<String> {
    let folder = root_folder(store, chat)?;
    nearest(store, &folder.id).and_then(denial_of)
}

fn denial_of(folder: &FolderRecord) -> Option<String> {
    folder
        .write_deny
        .denied
        .then(|| folder.write_deny.reason.clone())
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;
    use crate::test_support::state;

    const REASON: &str = "Read-only: this branch is locked";

    fn folders() -> [Value; 6] {
        [
            json!({"id": "w", "owner": "ext", "path": "/w", "writeDeny": {"denied": true, "reason": REASON}}),
            json!({"id": "o", "owner": "ext", "path": "/o"}),
            json!({"id": "u", "parentId": "w", "path": "/w/u"}),
            json!({"id": "mine", "owner": "user", "parentId": "w", "path": "/w/mine"}),
            json!({"id": "l", "parentId": "o"}),
            json!({"id": "s", "owner": "ext", "parentId": "w", "path": "/s"}),
        ]
    }

    fn locked() -> State {
        let (mut state, _) = state();
        let store = &mut state.hosts[0].store;
        for row in folders() {
            let id = row["id"].as_str().unwrap().to_owned();
            store
                .folders
                .put(&id, 1, serde_json::from_value(row).unwrap());
        }
        let threads = [
            ("a", "w"),
            ("b", "u"),
            ("c", "o"),
            ("d", "l"),
            ("e", "s"),
            ("f", "mine"),
        ];
        for (chat, at) in threads {
            let row = json!({"thread": chat, "folderId": at});
            store
                .threads
                .put(chat, 1, serde_json::from_value(row).unwrap());
        }
        state
    }

    #[test]
    fn a_chat_is_read_only_with_the_reason_of_its_nearest_owned_folder() {
        let state = locked();
        let cases = [
            ("on the locked worktree", "a", Some(REASON)),
            ("in a plain folder inside it", "b", Some(REASON)),
            ("in a user folder inside it", "f", Some(REASON)),
            ("on an open worktree", "c", None),
            ("in a user folder inside an open one", "d", None),
            ("on an owned folder below a locked one", "e", None),
            ("an unknown chat", "nope", None),
        ];
        for (name, chat, expected) in cases {
            assert_eq!(of(&state, chat).as_deref(), expected, "{name}");
        }
    }
}
