use crate::model::live::held::{
    Entities, EntityKind, FolderRecord, FolderStateKind, OperationRecord, OperationState,
    ThreadRecord,
};
use crate::model::live::intents::placing::Placing;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Intent {
    FolderNamed {
        folder: String,
        name: String,
    },
    ThreadNamed {
        thread: String,
        name: String,
    },
    SpaceNamed {
        space: String,
        name: String,
    },
    ThreadPlaced {
        thread: String,
        placing: Placing,
    },
    FolderPlaced {
        folder: String,
        placing: Placing,
    },
    FolderMade {
        space: String,
        folder: String,
        parent: String,
        name: String,
    },
    OperationRetried {
        operation: String,
    },
    FolderRetried {
        folder: String,
    },
    Dismissed {
        operation: String,
    },
    MoveCancelled {
        thread: String,
    },
}

impl Intent {
    pub(crate) fn record(&self) -> (EntityKind, &str) {
        match self {
            Self::FolderNamed { folder, .. }
            | Self::FolderPlaced { folder, .. }
            | Self::FolderMade { folder, .. }
            | Self::FolderRetried { folder } => (EntityKind::Folder, folder),
            Self::ThreadNamed { thread, .. }
            | Self::ThreadPlaced { thread, .. }
            | Self::MoveCancelled { thread } => (EntityKind::Thread, thread),
            Self::SpaceNamed { space, .. } => (EntityKind::Space, space),
            Self::OperationRetried { operation } | Self::Dismissed { operation } => {
                (EntityKind::Operation, operation)
            },
        }
    }

    pub(crate) fn placing(&self) -> Option<&Placing> {
        match self {
            Self::ThreadPlaced { placing, .. } | Self::FolderPlaced { placing, .. } => {
                Some(placing)
            },
            _ => None,
        }
    }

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
                .is_none_or(|thread| thread_is_at(thread, placing)),
            Self::FolderPlaced { placing, .. } => store
                .folders
                .get(id)
                .is_none_or(|folder| folder_is_at(folder, placing)),
            Self::FolderMade { .. } => store.folders.get(id).is_some(),
            Self::OperationRetried { .. } => store
                .operations
                .get(id)
                .is_none_or(|operation| !is_retryable(operation)),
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

    pub(crate) fn show_on(
        &self,
        view: &mut Entities,
    ) {
        let (_, id) = self.record();
        match self {
            Self::FolderNamed { name, .. } => view
                .folders
                .alter(id, |folder| folder.style.label.clone_from(name)),
            Self::ThreadNamed { name, .. } => view
                .threads
                .alter(id, |thread| thread.title.clone_from(name)),
            Self::SpaceNamed { name, .. } => {
                view.spaces.alter(id, |space| space.name.clone_from(name));
            },
            Self::FolderMade { .. } => self.show_made(view),
            Self::OperationRetried { .. } => show_retried(view, id),
            Self::FolderRetried { .. } => view
                .folders
                .alter(id, |folder| folder.state.kind = FolderStateKind::Busy),
            Self::Dismissed { .. } => view
                .operations
                .alter(id, |operation| operation.dismissed = true),
            Self::MoveCancelled { .. } => {
                view.threads.alter(id, |thread| thread.pending_move.clear());
            },
            Self::ThreadPlaced { .. } | Self::FolderPlaced { .. } => {},
        }
    }

    fn show_made(
        &self,
        view: &mut Entities,
    ) {
        let Self::FolderMade {
            space,
            folder,
            parent,
            name,
        } = self
        else {
            return;
        };
        if view.folders.get(folder).is_some() {
            return;
        }
        let mut made = FolderRecord {
            id: folder.clone(),
            space_id: space.clone(),
            parent_id: parent.clone(),
            order: i64::MAX,
            ..FolderRecord::default()
        };
        made.style.label.clone_from(name);
        view.folders.put(folder, 0, made);
    }
}

fn thread_is_at(
    thread: &ThreadRecord,
    placing: &Placing,
) -> bool {
    let filed = Some(&thread.parent_thread_id).filter(|parent| !parent.is_empty());
    filed.unwrap_or(&thread.folder_id) == &placing.parent && is_nth(thread.order, placing)
}

fn folder_is_at(
    folder: &FolderRecord,
    placing: &Placing,
) -> bool {
    folder.parent_id == placing.parent && is_nth(folder.order, placing)
}

fn is_nth(
    order: i64,
    placing: &Placing,
) -> bool {
    usize::try_from(order).is_ok_and(|order| order == placing.index)
}

fn is_retryable(operation: &OperationRecord) -> bool {
    matches!(
        operation.state,
        OperationState::Failed | OperationState::Lapsed
    )
}

fn show_retried(
    view: &mut Entities,
    operation: &str,
) {
    let folder = view
        .operations
        .get(operation)
        .map(|held| held.folder_id.clone());
    view.operations.alter(operation, |held| {
        held.state = OperationState::Running;
        held.error = None;
    });
    let Some(folder) = folder else {
        return;
    };
    view.folders.alter(&folder, busy_again);
}

fn busy_again(folder: &mut FolderRecord) {
    if folder.state.kind == FolderStateKind::Failed {
        folder.state.kind = FolderStateKind::Busy;
    }
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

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

    #[test]
    fn a_placed_row_is_recorded_once_it_has_that_parent_and_position() {
        let store = store_of(&[
            ("thread", "t", r#"{"thread":"t","folderId":"f","order":1}"#),
            (
                "thread",
                "c",
                r#"{"thread":"c","folderId":"f","parentThreadId":"t"}"#,
            ),
            ("folder", "f", r#"{"id":"f","parentId":"r","order":2}"#),
        ]);
        let thread = |id: &str, placing| Intent::ThreadPlaced {
            thread: id.into(),
            placing,
        };
        let folder = |placing| Intent::FolderPlaced {
            folder: "f".into(),
            placing,
        };
        let cases = [
            (thread("t", placing("f", 1)), true),
            (thread("t", placing("f", 0)), false),
            (thread("t", placing("g", 1)), false),
            (thread("c", placing("t", 0)), true),
            (folder(placing("r", 2)), true),
            (folder(placing("", 2)), false),
        ];
        for (intent, recorded) in cases {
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

    #[test]
    fn a_retried_operation_runs_and_its_failed_folder_is_busy() {
        let mut view = store();
        let retried = Intent::OperationRetried {
            operation: "o".into(),
        };
        retried.show_on(&mut view);
        let state = view.folders.get("f").map(|folder| folder.state.kind);
        assert_eq!(state, Some(FolderStateKind::Busy));
        let shown: Value = json!(view.operations.get("o").unwrap().state);
        assert_eq!(shown, "running");
    }
}
