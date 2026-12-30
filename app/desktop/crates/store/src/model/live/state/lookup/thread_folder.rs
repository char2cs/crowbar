use std::path::PathBuf;

use crate::model::live::held::{Entities, FolderRecord, ThreadRecord};
use crate::model::sidebar::reads::owner_of::nearest;

const MAX_DEPTH: usize = 64;

pub(crate) fn root_of(
    store: &Entities,
    thread: &str,
) -> Option<PathBuf> {
    let held = store.threads.get(thread)?;
    let path = root_folder(store, thread).map(|folder| folder.path.as_str());
    let space = || {
        store
            .spaces
            .get(&held.space_id)
            .map(|space| space.root.as_str())
    };
    path.or_else(space)
        .filter(|path| !path.is_empty())
        .map(PathBuf::from)
}

pub(crate) fn row_root(
    store: &Entities,
    folder: &str,
) -> Option<PathBuf> {
    let row = store.folders.get(folder)?;
    let own = Some(row.path.as_str()).filter(|path| !path.is_empty());
    let space = || {
        store
            .spaces
            .get(&row.space_id)
            .map(|space| space.root.as_str())
    };
    own.or_else(space)
        .filter(|path| !path.is_empty())
        .map(PathBuf::from)
}

pub(crate) fn root_folder<'a>(
    store: &'a Entities,
    thread: &str,
) -> Option<&'a FolderRecord> {
    let first = store.threads.get(thread);
    let lineage = std::iter::successors(first, |at| store.threads.get(&at.parent_thread_id));
    lineage
        .take(MAX_DEPTH)
        .find_map(|at| own_path(store, at).or_else(|| above_path(store, at)))
}

pub(crate) fn owned_folder<'a>(
    store: &'a Entities,
    thread: &str,
) -> Option<&'a FolderRecord> {
    let held = store.threads.get(thread)?;
    keyed_by(store, thread).or_else(|| nearest(store, &held.folder_id))
}

fn keyed_by<'a>(
    store: &'a Entities,
    thread: &str,
) -> Option<&'a FolderRecord> {
    store
        .folders
        .values()
        .find(|folder| folder.for_thread == thread && !folder.detached)
}

fn own_path<'a>(
    store: &'a Entities,
    thread: &ThreadRecord,
) -> Option<&'a FolderRecord> {
    keyed_by(store, &thread.thread).filter(|folder| !folder.path.is_empty())
}

fn above_path<'a>(
    store: &'a Entities,
    thread: &ThreadRecord,
) -> Option<&'a FolderRecord> {
    let first = store.folders.get(&thread.folder_id);
    let above = std::iter::successors(first, |at| store.folders.get(&at.parent_id));
    above.take(MAX_DEPTH).find(|folder| !folder.path.is_empty())
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::{Value, json};

    use super::*;

    fn folders() -> [(&'static str, Value); 6] {
        [
            ("space", json!({"id": "p", "root": "/space"})),
            (
                "folder",
                json!({"id": "user", "owner": "user", "path": "/notes"}),
            ),
            ("folder", json!({"id": "inside", "parentId": "user"})),
            (
                "folder",
                json!({"id": "made", "parentId": "user", "owner": "git", "path": "/tree", "forThread": "own"}),
            ),
            (
                "folder",
                json!({"id": "gone", "owner": "git", "path": "/old", "forThread": "lost", "detached": true}),
            ),
            (
                "folder",
                json!({"id": "empty", "parentId": "user", "owner": "git", "forThread": "making"}),
            ),
        ]
    }

    fn threads() -> [Value; 6] {
        [
            json!({"thread": "own", "folderId": "user"}),
            json!({"thread": "child", "parentThreadId": "own"}),
            json!({"thread": "filed", "folderId": "inside"}),
            json!({"thread": "making", "folderId": "user"}),
            json!({"thread": "lost"}),
            json!({"thread": "loose"}),
        ]
    }

    fn store() -> Entities {
        let mut store = Entities::default();
        for (kind, data) in folders() {
            store.apply(entity(kind, ("id", data)));
        }
        for mut data in threads() {
            data["spaceId"] = json!("p");
            store.apply(entity("thread", ("thread", data)));
        }
        store
    }

    fn entity(
        kind: &str,
        (key, data): (&str, Value),
    ) -> Frame {
        Frame::Entity {
            scope: "spaces".into(),
            kind: kind.into(),
            id: data[key].as_str().unwrap_or_default().to_owned(),
            v: 1,
            data: Some(data),
            gone: false,
        }
    }

    #[test]
    fn a_thread_works_in_its_own_folder_else_the_one_above_else_its_parents_else_the_space() {
        let store = store();
        let cases = [
            ("own", Some("/tree")),
            ("child", Some("/tree")),
            ("filed", Some("/notes")),
            ("making", Some("/notes")),
            ("lost", Some("/space")),
            ("loose", Some("/space")),
            ("unknown", None),
        ];
        for (thread, root) in cases {
            assert_eq!(root_of(&store, thread), root.map(PathBuf::from), "{thread}");
        }
    }

    #[test]
    fn a_thread_owns_its_keyed_folder_else_the_nearest_owned_one_above() {
        let store = store();
        let cases = [
            ("own", Some("made")),
            ("making", Some("empty")),
            ("filed", None),
            ("lost", None),
        ];
        for (thread, folder) in cases {
            let owned = owned_folder(&store, thread).map(|folder| folder.id.as_str());
            assert_eq!(owned, folder, "{thread}");
        }
    }
}
