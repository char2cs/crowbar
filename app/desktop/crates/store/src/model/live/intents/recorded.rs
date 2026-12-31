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
                .is_none_or(|thread| !thread.is_moving()),
            Self::ActionRun(_) => false,
        }
    }

    pub(crate) fn waits(
        &self,
        store: &Entities,
    ) -> bool {
        let Self::ThreadPlaced { thread, .. } = self else {
            return false;
        };
        store
            .threads
            .get(thread)
            .is_some_and(ThreadRecord::is_moving)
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
    let level = (thread.space_id.as_str(), parent_of(thread));
    level.1 == placing.parent && rows_before(store, level, thread.order) == placing.index
}

fn folder_is_at(
    store: &Entities,
    folder: &FolderRecord,
    placing: &Placing,
) -> bool {
    let level = (folder.space_id.as_str(), folder.parent_id.as_str());
    level.1 == placing.parent && rows_before(store, level, folder.order) == placing.index
}

fn parent_of(thread: &ThreadRecord) -> &str {
    let filed = Some(&thread.parent_thread_id).filter(|parent| !parent.is_empty());
    filed.unwrap_or(&thread.folder_id)
}

fn rows_before(
    store: &Entities,
    level: (&str, &str),
    order: i64,
) -> usize {
    let threads = store
        .threads
        .values()
        .filter(|thread| (thread.space_id.as_str(), parent_of(thread)) == level)
        .map(|thread| thread.order);
    let folders = store
        .folders
        .values()
        .filter(|folder| (folder.space_id.as_str(), folder.parent_id.as_str()) == level)
        .map(|folder| folder.order);
    threads
        .chain(folders)
        .filter(|other| *other < order)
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
        ])
    }

    fn placed_intent((id, parent, index): Placed) -> Intent {
        let (id, placing) = (id.to_owned(), placing(parent, index));
        match id.as_str() {
            "f" | "g" => Intent::FolderPlaced {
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

    const CASES: [(Placed, bool); 9] = [
        (("t", "f", 1), true),
        (("t", "f", 0), false),
        (("t", "g", 1), false),
        (("new", "f", 0), true),
        (("c", "t", 0), true),
        (("g", "f", 2), true),
        (("g", "f", 3), false),
        (("f", "r", 0), true),
        (("f", "", 0), false),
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
