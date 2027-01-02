use crate::model::live::held::{
    Entities, EntityKind, FolderRecord, FolderStateKind, OperationState, ThreadRecord,
};
use crate::model::live::intents::held_action::HeldAction;
use crate::model::live::intents::placing::Placing;

#[derive(Debug, Clone, PartialEq)]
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
    SpaceThemed {
        space: String,
        theme: String,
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
    OperationCancelled {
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
    ActionRun(Box<HeldAction>),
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
            Self::SpaceNamed { space, .. } | Self::SpaceThemed { space, .. } => {
                (EntityKind::Space, space)
            },
            Self::ActionRun(action) => (EntityKind::Space, &action.space),
            Self::OperationRetried { operation }
            | Self::OperationCancelled { operation }
            | Self::Dismissed { operation } => (EntityKind::Operation, operation),
        }
    }

    pub(crate) fn action(&self) -> Option<&HeldAction> {
        match self {
            Self::ActionRun(action) => Some(action),
            _ => None,
        }
    }

    pub(crate) fn refused_stays(
        &mut self,
        reason: &str,
    ) -> bool {
        match self {
            Self::ActionRun(action) => {
                action.fail(reason);
                true
            },
            _ => false,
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
            Self::SpaceThemed { theme, .. } => {
                view.spaces.alter(id, |space| space.theme.clone_from(theme));
            },
            Self::FolderMade { .. } => self.show_made(view),
            Self::OperationRetried { .. } => show_retried(view, id),
            Self::OperationCancelled { .. } => view
                .operations
                .alter(id, |operation| operation.state = OperationState::Cancelled),
            Self::FolderRetried { .. } => view
                .folders
                .alter(id, |folder| folder.state.kind = FolderStateKind::Busy),
            Self::Dismissed { .. } => view
                .operations
                .alter(id, |operation| operation.dismissed = true),
            Self::MoveCancelled { .. } => {
                view.threads.alter(id, ThreadRecord::stay);
            },
            Self::ThreadPlaced { .. } | Self::FolderPlaced { .. } | Self::ActionRun(_) => {},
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
            (
                "folder",
                "f",
                r#"{"id":"f","spaceId":"p","state":{"kind":"failed"}}"#,
            ),
            (
                "operation",
                "o",
                r#"{"id":"o","state":"lapsed","folderId":"f"}"#,
            ),
        ])
    }

    #[test]
    fn a_cancelled_operation_is_over_at_once() {
        let mut view = store_of(&[("operation", "o", r#"{"id":"o","state":"running"}"#)]);
        let cancelled = Intent::OperationCancelled {
            operation: "o".into(),
        };
        assert!(!cancelled.is_recorded(&view));
        cancelled.show_on(&mut view);
        assert!(cancelled.is_recorded(&view));
        let shown: Value = json!(view.operations.get("o").unwrap().state);
        assert_eq!(shown, "cancelled");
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
