use sidebar::{Operation, OperationPhase, Row, RowKind, Titling, Worktree};

use crate::live::ChatRecord;
use crate::live::FolderRecord;
use crate::live::FolderStateKind;
use crate::live::PendingRow;
use crate::rows::emitter::Emitter;
use crate::rows::look::{activity_of, title_of, titling_of};

const TITLE_FROM_LABEL: &str = "label";

type TitledBy<'a> = Option<(Option<&'a ChatRecord>, Option<&'a PendingRow>)>;

impl Emitter<'_> {
    pub(crate) fn owned(
        &self,
        folder: &FolderRecord,
        depth: u8,
    ) -> Row {
        let thread = self.owners.get(&folder.id).filter(|id| !id.is_empty());
        let chat = thread.and_then(|id| self.store.chats.get(id));
        let pending = thread.and_then(|id| self.pending.iter().find(|row| &row.id == id));
        let keyed = chat.is_some() || pending.is_some();
        let titled_by =
            (keyed && folder.style.title_from != TITLE_FROM_LABEL).then_some((chat, pending));
        let id = thread.filter(|_| keyed).unwrap_or(&folder.id);
        let kind = kind_of(&titled_by);
        let (label, titling) = headline(folder, titled_by);
        let mut row = Row::new(id.as_str(), kind, depth, label);
        row.titling = titling;
        row.activity = activity_of(chat.map_or_default(|chat| chat.working));
        row.worktree = Worktree::Owned;
        row.pending_move =
            chat.and_then(|chat| chat.pending_move.as_ref().map(|m| m.label.clone()));
        row.operation = operation_of(folder, pending);
        row
    }
}

fn kind_of(titled_by: &TitledBy<'_>) -> RowKind {
    if titled_by.is_some() {
        return RowKind::Chat;
    }
    RowKind::Folder
}

fn headline(
    folder: &FolderRecord,
    titled_by: TitledBy<'_>,
) -> (String, Titling) {
    let Some((chat, pending)) = titled_by else {
        return (label_of(folder), Titling::Final);
    };
    match (chat, pending) {
        (Some(chat), _) => (title_of(&chat.title).to_owned(), titling_of(&chat.title)),
        (None, Some(pending)) => (pending.label.clone(), Titling::Provisional),
        (None, None) => (label_of(folder), Titling::Final),
    }
}

pub(crate) fn label_of(folder: &FolderRecord) -> String {
    [&folder.style.label, &folder.name]
        .into_iter()
        .find(|text| !text.is_empty())
        .cloned()
        .unwrap_or_default()
}

fn operation_of(
    folder: &FolderRecord,
    pending: Option<&PendingRow>,
) -> Option<Operation> {
    let label = label_of(folder);
    let phase = match folder.state.kind {
        FolderStateKind::Busy => OperationPhase::Running,
        FolderStateKind::Failed => OperationPhase::Failed {
            reason: folder.state.reason.clone(),
        },
        FolderStateKind::Ready => return pending.map(pending_operation),
    };
    Some(Operation { label, phase })
}

fn pending_operation(pending: &PendingRow) -> Operation {
    let phase = match &pending.failure {
        Some(reason) => OperationPhase::Failed {
            reason: reason.clone(),
        },
        None => OperationPhase::Running,
    };
    Operation {
        label: pending.label.clone(),
        phase,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn folder(
        label: &str,
        name: &str,
    ) -> FolderRecord {
        let mut folder = FolderRecord::default();
        folder.style.label = label.into();
        folder.name = name.into();
        folder
    }

    #[test]
    fn a_folder_reads_its_style_label_then_its_name() {
        let cases = [("feat", "old", "feat"), ("", "old", "old"), ("", "", "")];
        for (label, name, expected) in cases {
            assert_eq!(label_of(&folder(label, name)), expected, "{label}/{name}");
        }
    }

    #[test]
    fn the_folders_state_wins_over_a_pending_thread_and_ready_shows_the_pending_one() {
        let pending = PendingRow {
            id: "t".into(),
            label: "New thread".into(),
            project: "p".into(),
            scope: String::new(),
            parent: String::new(),
            failure: Some("no provider".into()),
            operation: None,
        };
        let mut busy = folder("feat", "");
        busy.state.kind = FolderStateKind::Busy;
        let phase = |folder: &FolderRecord, pending: Option<&PendingRow>| {
            operation_of(folder, pending).map(|op| (op.label, op.phase))
        };
        assert_eq!(
            phase(&busy, Some(&pending)),
            Some(("feat".to_owned(), OperationPhase::Running))
        );
        let failed = OperationPhase::Failed {
            reason: "no provider".into(),
        };
        assert_eq!(
            phase(&folder("feat", ""), Some(&pending)),
            Some(("New thread".to_owned(), failed))
        );
        assert_eq!(phase(&folder("feat", ""), None), None);
    }
}
