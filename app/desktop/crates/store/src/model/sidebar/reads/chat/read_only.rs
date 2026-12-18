use crate::model::live::{Entities, FolderRecord, State};

const MAX_DEPTH: usize = 64;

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
    let thread = store.threads.get(chat)?;
    let first = store.folders.get(&thread.folder_id);
    let above = std::iter::successors(first, |folder| store.folders.get(&folder.parent_id));
    let owner = above
        .take(MAX_DEPTH)
        .find(|folder| !folder.owner.is_empty());
    owner.and_then(denial_of)
}

fn denial_of(folder: &FolderRecord) -> Option<String> {
    folder
        .write_deny
        .denied
        .then(|| folder.write_deny.reason.clone())
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_chat_is_read_only_with_the_reason_of_its_nearest_owned_folder() {
        let (mut state, _) = state();
        let store = &mut state.hosts[0].store;
        let reason = "Read-only: this branch is locked";
        let rows = [
            json!({"id": "w", "owner": "ext", "writeDeny": {"denied": true, "reason": reason}}),
            json!({"id": "o", "owner": "ext"}),
            json!({"id": "u", "parentId": "w"}),
            json!({"id": "l", "parentId": "o"}),
            json!({"id": "s", "owner": "ext", "parentId": "w"}),
        ];
        for row in rows {
            let id = row["id"].as_str().unwrap().to_owned();
            store
                .folders
                .put(&id, 1, serde_json::from_value(row).unwrap());
        }
        for (chat, at) in [("a", "w"), ("b", "u"), ("c", "o"), ("d", "l"), ("e", "s")] {
            let row = json!({"thread": chat, "folderId": at});
            store
                .threads
                .put(chat, 1, serde_json::from_value(row).unwrap());
        }
        let cases = [
            ("on the locked worktree", "a", Some(reason)),
            ("in a user folder inside it", "b", Some(reason)),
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
