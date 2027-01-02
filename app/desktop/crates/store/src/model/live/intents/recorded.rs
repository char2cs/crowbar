use std::collections::HashMap;

use crate::model::live::held::{
    Entities, FolderRecord, FolderStateKind, OperationRecord, OperationState, ThreadRecord,
};
use crate::model::live::intents::intent::Intent;
use crate::model::live::intents::placing::Placing;

impl Intent {
    pub(crate) fn is_recorded(
        &self,
        store: &Entities,
    ) -> bool {
        let (_, id) = self.record();
        match self {
            Self::FolderNamed { .. } | Self::ThreadNamed { .. } | Self::SpaceNamed { .. } => {
                self.is_named(store)
            },
            Self::ThreadPlaced { placing, .. } => store
                .threads
                .get(id)
                .is_none_or(|thread| thread_is_at(store, thread, placing)),
            Self::FolderPlaced { placing, .. } => store
                .folders
                .get(id)
                .is_none_or(|folder| folder_is_at(store, folder, placing)),
            Self::FolderMade { .. } => store.folders.get(id).is_some(),
            Self::OperationRetried { .. } => store
                .operations
                .get(id)
                .is_none_or(|operation| !is_retryable(operation)),
            Self::OperationCancelled { .. } => store
                .operations
                .get(id)
                .is_none_or(|operation| !is_open(operation)),
            Self::FolderRetried { .. } => store
                .folders
                .get(id)
                .is_none_or(|folder| folder.state.kind != FolderStateKind::Failed),
            Self::Dismissed { .. } => store
                .operations
                .get(id)
                .is_none_or(|operation| operation.dismissed),
            Self::MoveCancelled { .. } => store
                .threads
                .get(id)
                .is_none_or(|thread| thread.pending_move.is_empty()),
            Self::ActionRun(_) => false,
        }
    }

    fn is_named(
        &self,
        store: &Entities,
    ) -> bool {
        let (_, id) = self.record();
        match self {
            Self::FolderNamed { name, .. } => store
                .folders
                .get(id)
                .is_none_or(|folder| &folder.style.label == name),
            Self::ThreadNamed { name, .. } => store
                .threads
                .get(id)
                .is_none_or(|thread| &thread.title == name),
            Self::SpaceNamed { name, .. } => {
                store.spaces.get(id).is_none_or(|space| &space.name == name)
            },
            _ => false,
        }
    }
}

fn thread_is_at(
    store: &Entities,
    thread: &ThreadRecord,
    placing: &Placing,
) -> bool {
    let level = (thread.space_id.as_str(), parent_of(store, thread));
    is_at(store, (level, thread.order), placing)
}

fn folder_is_at(
    store: &Entities,
    folder: &FolderRecord,
    placing: &Placing,
) -> bool {
    let level = (folder.space_id.as_str(), folder.row_parent(store));
    is_at(store, (level, folder.order), placing)
}

fn parent_of<'a>(
    store: &Entities,
    thread: &'a ThreadRecord,
) -> &'a str {
    if store.threads.get(&thread.parent_thread_id).is_some() {
        return &thread.parent_thread_id;
    }
    &thread.folder_id
}

fn is_at(
    store: &Entities,
    (recorded, order): ((&str, &str), i64),
    placing: &Placing,
) -> bool {
    let homes = homes_of(store);
    let level = (recorded.0, row_of(&homes, recorded.1));
    level.1 == row_of(&homes, &placing.parent)
        && rows_before(store, (&homes, level), order) == placing.index
}

type Homes<'a> = HashMap<&'a str, &'a str>;

fn homes_of(store: &Entities) -> Homes<'_> {
    store
        .folders
        .values()
        .filter(|folder| !folder.detached && !folder.for_thread.is_empty())
        .map(|folder| (folder.for_thread.as_str(), folder.id.as_str()))
        .collect()
}

fn row_of<'a>(
    homes: &Homes<'a>,
    id: &'a str,
) -> &'a str {
    homes.get(id).copied().unwrap_or(id)
}

fn rows_before(
    store: &Entities,
    (homes, level): (&Homes<'_>, (&str, &str)),
    order: i64,
) -> usize {
    let threads = store
        .threads
        .values()
        .filter(|thread| !homes.contains_key(thread.thread.as_str()))
        .map(|thread| {
            (
                (thread.space_id.as_str(), parent_of(store, thread)),
                thread.order,
            )
        });
    let folders = store.folders.values().map(|folder| {
        (
            (folder.space_id.as_str(), folder.row_parent(store)),
            folder.order,
        )
    });
    threads
        .chain(folders)
        .filter(|((space, parent), other)| {
            (*space, row_of(homes, parent)) == level && *other < order
        })
        .count()
}

fn is_open(operation: &OperationRecord) -> bool {
    matches!(
        operation.state,
        OperationState::Accepted | OperationState::Running
    )
}

fn is_retryable(operation: &OperationRecord) -> bool {
    matches!(
        operation.state,
        OperationState::Failed | OperationState::Lapsed
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::store_of;

    fn store() -> Entities {
        store_of(&[
            ("space", "p", r#"{"id":"p","name":"Old"}"#),
            (
                "folder",
                "f",
                r#"{"id":"f","spaceId":"p","style":{"label":"Old"},"state":{"kind":"failed"}}"#,
            ),
            (
                "thread",
                "t",
                r#"{"thread":"t","spaceId":"p","title":"Old","pendingMove":"w"}"#,
            ),
            (
                "operation",
                "o",
                r#"{"id":"o","state":"lapsed","folderId":"f"}"#,
            ),
        ])
    }

    fn named(id: &str) -> [Intent; 3] {
        let (id, name) = (id.to_owned(), "New".to_owned());
        [
            Intent::FolderNamed {
                folder: id.clone(),
                name: name.clone(),
            },
            Intent::ThreadNamed {
                thread: id.clone(),
                name: name.clone(),
            },
            Intent::SpaceNamed { space: id, name },
        ]
    }

    fn every_intent() -> Vec<Intent> {
        let [folder, _, _] = named("f");
        let [_, thread, _] = named("t");
        let [_, _, space] = named("p");
        let operation = || "o".to_owned();
        vec![
            folder,
            thread,
            space,
            Intent::FolderMade {
                space: "p".into(),
                folder: "n".into(),
                parent: "f".into(),
                name: "New".into(),
            },
            Intent::OperationRetried {
                operation: operation(),
            },
            Intent::FolderRetried { folder: "f".into() },
            Intent::Dismissed {
                operation: operation(),
            },
            Intent::MoveCancelled { thread: "t".into() },
        ]
    }

    #[test]
    fn an_intent_is_not_recorded_until_the_view_of_it_is() {
        for intent in every_intent() {
            let mut view = store();
            assert!(!intent.is_recorded(&view), "{intent:?}");
            intent.show_on(&mut view);
            assert!(intent.is_recorded(&view), "{intent:?}");
        }
    }

    fn placing(
        parent: &str,
        index: usize,
    ) -> Placing {
        Placing {
            row: "t".into(),
            under: parent.into(),
            parent: parent.into(),
            index,
        }
    }

    fn placed_rows() -> Entities {
        store_of(&[
            (
                "thread",
                "new",
                r#"{"thread":"new","folderId":"f","order":-1}"#,
            ),
            ("thread", "t", r#"{"thread":"t","folderId":"f","order":0}"#),
            ("folder", "g", r#"{"id":"g","parentId":"f","order":3}"#),
            (
                "thread",
                "other",
                r#"{"thread":"other","spaceId":"q","folderId":"f","order":-2}"#,
            ),
            (
                "thread",
                "c",
                r#"{"thread":"c","folderId":"f","parentThreadId":"t"}"#,
            ),
            ("folder", "f", r#"{"id":"f","parentId":"r","order":7}"#),
            (
                "folder",
                "w",
                r#"{"id":"w","parentId":"r","parentThreadId":"t","forThread":"kid","order":2}"#,
            ),
            (
                "thread",
                "kid",
                r#"{"thread":"kid","folderId":"w","parentThreadId":"t"}"#,
            ),
            (
                "folder",
                "v",
                r#"{"id":"v","parentId":"h","parentThreadId":"missing"}"#,
            ),
        ])
    }

    fn merged_row() -> Entities {
        let git = r#"{"id":"wt","parentId":"r","forThread":"own"}"#;
        store_of(&[
            ("folder", "wt", git),
            ("thread", "own", r#"{"thread":"own","folderId":"wt"}"#),
            (
                "thread",
                "hung",
                r#"{"thread":"hung","folderId":"wt","parentThreadId":"own","order":0}"#,
            ),
            ("folder", "g", r#"{"id":"g","parentId":"wt","order":1}"#),
            (
                "thread",
                "filed",
                r#"{"thread":"filed","folderId":"wt","order":2}"#,
            ),
            (
                "folder",
                "w",
                r#"{"id":"w","parentId":"wt","parentThreadId":"own","forThread":"kid","order":3}"#,
            ),
        ])
    }

    #[test]
    fn a_row_below_a_worktree_row_is_recorded_by_either_id_among_both_kinds() {
        let store = merged_row();
        for (at, row) in ["hung", "g", "filed", "w"].into_iter().enumerate() {
            let recorded =
                |(parent, index)| placed_intent((row, parent, index)).is_recorded(&store);
            let found = [("own", at), ("wt", at), ("own", at + 1)].map(recorded);
            assert_eq!(found, [true, true, false], "{row}");
        }
    }

    fn placed_intent((id, parent, index): Placed) -> Intent {
        let (id, placing) = (id.to_owned(), placing(parent, index));
        match id.as_str() {
            "f" | "g" | "v" | "w" => Intent::FolderPlaced {
                folder: id,
                placing,
            },
            _ => Intent::ThreadPlaced {
                thread: id,
                placing,
            },
        }
    }

    type Placed = (&'static str, &'static str, usize);

    const CASES: [(Placed, bool); 12] = [
        (("t", "f", 1), true),
        (("t", "f", 0), false),
        (("t", "g", 1), false),
        (("new", "f", 0), true),
        (("c", "t", 0), true),
        (("g", "f", 2), true),
        (("g", "f", 3), false),
        (("f", "r", 0), true),
        (("f", "", 0), false),
        (("w", "t", 1), true),
        (("w", "r", 0), false),
        (("v", "h", 0), true),
    ];

    #[test]
    fn a_placed_row_is_recorded_once_it_has_that_parent_and_position() {
        let store = placed_rows();
        for (placed, recorded) in CASES {
            let intent = placed_intent(placed);
            assert_eq!(intent.is_recorded(&store), recorded, "{intent:?}");
            let listed = intent.placing().map(|placing| placing.row.as_str());
            assert_eq!(listed, Some("t"));
        }
    }

    #[test]
    fn a_gone_record_has_nothing_left_to_show() {
        let empty = store_of(&[]);
        for intent in every_intent() {
            let made = matches!(intent, Intent::FolderMade { .. });
            assert_eq!(intent.is_recorded(&empty), !made, "{intent:?}");
        }
    }
}
