use sidebar::{Font, Operation, OperationId, OperationPhase, Row, RowId, RowKind, Titling};
use slotview::{Item, Subtitle};

use crate::model::live::Entities;
use crate::model::live::FolderRecord;
use crate::model::live::FolderStateKind;
use crate::model::live::OperationState;
use crate::model::live::PendingRow;
use crate::model::live::ThreadRecord;
use crate::model::sidebar::reads::owner_of::{is_owned, nearest};
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::model::sidebar::rows::appearance::level::Level;
use crate::model::sidebar::rows::appearance::line::Line;
use crate::model::sidebar::rows::appearance::look::{
    activity_of, label_of, move_label, title_of, titling_of,
};
use crate::model::sidebar::rows::emission::emitter::Emitter;
use crate::model::sidebar::rows::emission::folder_mark;
use crate::model::sidebar::rows::spaces::pending::{operation_shown, progress_of};
use crate::slots::{Target, TargetKind};

const TITLE_FROM_LABEL: &str = "label";

type TitledBy<'a> = Option<(Option<&'a ThreadRecord>, Option<&'a PendingRow>)>;

impl Emitter<'_> {
    pub(crate) fn owned(
        &self,
        folder: &FolderRecord,
        depth: u8,
    ) -> Row {
        let thread = self.owners.get(&folder.id).filter(|id| !id.is_empty());
        let chat = thread.and_then(|id| self.store.threads.get(id));
        let failed = folder.state.kind == FolderStateKind::Failed;
        let may_still_arrive = chat.is_some() || !failed;
        let pending = thread
            .filter(|_| may_still_arrive)
            .and_then(|id| self.pending_for(id));
        let keyed = chat.is_some() || pending.is_some();
        let titled_by = (keyed && !is_labelled(folder)).then_some((chat, pending));
        let id = thread.filter(|_| keyed).unwrap_or(&folder.id);
        let kind = kind_of(&titled_by);
        let (label, titling) = headline(folder, titled_by);
        let mut row = Row::new(id.as_str(), kind, depth, label);
        row.titling = titling;
        row.activity = activity_of(chat);
        row.pending_move = chat.and_then(|chat| move_label(self.store, chat));
        row.operation = operation_of(self.store, folder, pending);
        self.dress(&mut row, (folder, thread.filter(|_| keyed)), self.decor);
        let orphaned = thread.is_some() && !keyed;
        if orphaned && failed {
            self.decor.withhold_retry(&mut row.actions);
        }
        row
    }

    pub(crate) fn off_owner_of(
        &self,
        folder: &str,
    ) -> Option<String> {
        let owner = &nearest(self.store, folder)?.owner;
        self.decor
            .is_off(owner)
            .then(|| self.decor.owner_name(owner))
    }

    pub(crate) fn inside_off_view(
        &self,
        folder: &str,
    ) -> bool {
        nearest(self.store, folder)
            .is_some_and(|owned| !owned.style.view.is_empty() && self.decor.is_off(&owned.owner))
    }

    fn filed_apart_from_its_thread(
        &self,
        folder: &FolderRecord,
    ) -> Option<RowId> {
        let above = self.store.threads.get(&folder.parent_thread_id)?;
        let home = self.store.folders.get(&folder.parent_id)?;
        let branch_of = |id: &str| nearest(self.store, id).map(|branch| &branch.id);
        if branch_of(&above.folder_id) == branch_of(&home.id) {
            return None;
        }
        let own = self.owners.get(&home.id);
        let drawn = own.filter(|id| self.store.threads.get(id).is_some());
        Some(RowId::from(drawn.unwrap_or(&home.id).as_str()))
    }

    fn dress(
        &self,
        row: &mut Row,
        (folder, thread): (&FolderRecord, Option<&String>),
        decor: &Decor<'_>,
    ) {
        let mut targets = vec![Target::new(TargetKind::Folder, &folder.id)];
        targets.extend(thread.map(|id| Target::new(TargetKind::Thread, id)));
        let owner = folder.owner.as_str();
        let owned = is_owned(folder);
        let parent = self.store.folders.get(&folder.parent_id);
        let level = Level::under(folder, parent);
        row.owner = owned.then(|| owner.to_owned());
        self.decorated(row, &targets);
        self.decor.offer_retry(&mut row.actions, (folder, &targets));
        row.owner_off = self.off_owner_of(&folder.id);
        row.owned_root = owned && level == Level::Top;
        row.filed_in = self.filed_apart_from_its_thread(folder);
        row.path = Some(folder.path.clone()).filter(|path| !path.is_empty());
        row.mark = folder_mark::of(folder, level, decor.icons);
        row.view = Some(folder.style.view.clone()).filter(|view| owned && !view.is_empty());
        row.greyed = self.inside_off_view(&folder.id);
        if row.kind == RowKind::Folder {
            row.font = Font::parse(&folder.style.font);
        }
        if row.subtitle.is_empty() {
            row.subtitle = styled_subtitle(folder, &row.label);
        }
    }
}

fn styled_subtitle(
    folder: &FolderRecord,
    headline: &str,
) -> Subtitle {
    let lines = [
        Line {
            text: &folder.style.label,
            mono: true,
        },
        Line {
            text: &folder.style.subtext,
            mono: false,
        },
    ];
    let shown = lines
        .iter()
        .filter(|line| !line.text.is_empty() && line.text != headline);
    let items: Vec<Item> = shown.map(Line::item).collect();
    Subtitle::from_items(&items)
}

pub(crate) fn is_labelled(folder: &FolderRecord) -> bool {
    folder.style.title_from == TITLE_FROM_LABEL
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

fn operation_of(
    store: &Entities,
    folder: &FolderRecord,
    pending: Option<&PendingRow>,
) -> Option<Operation> {
    let label = label_of(folder);
    let (phase, id, detail) = match folder.state.kind {
        FolderStateKind::Busy => {
            let detail = progress_of(store, &folder.state.operation);
            (OperationPhase::Running, busy_with(store, folder), detail)
        },
        FolderStateKind::Failed => {
            let attempt = pending.and_then(|row| row.failure.clone());
            let reason = attempt.unwrap_or_else(|| folder.state.reason.clone());
            (OperationPhase::Failed { reason }, None, None)
        },
        FolderStateKind::Ready => return pending.map(|row| operation_shown(store, row)),
    };
    Some(Operation {
        label,
        phase,
        id,
        detail,
        dismissible: true,
    })
}

fn busy_with(
    store: &Entities,
    folder: &FolderRecord,
) -> Option<OperationId> {
    let operation = Some(folder.state.operation.as_str());
    operation
        .filter(|id| !id.is_empty() && !is_cancelled(store, id))
        .map(OperationId::from)
}

fn is_cancelled(
    store: &Entities,
    operation: &str,
) -> bool {
    let held = store.operations.get(operation);
    held.is_some_and(|held| held.state == OperationState::Cancelled)
}

#[cfg(test)]
mod tests {
    use sidebar::OperationId;

    use super::*;
    use crate::model::live::OperationRecord;

    fn folder(label: &str) -> FolderRecord {
        let mut folder = FolderRecord::default();
        folder.style.label = label.into();
        folder
    }

    #[test]
    fn the_folders_state_wins_over_a_pending_thread_and_ready_shows_the_pending_one() {
        let pending = PendingRow {
            id: "t".into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: Some("no provider".into()),
            operation: None,
        };
        let mut busy = folder("feat");
        busy.state.kind = FolderStateKind::Busy;
        let phase = |folder: &FolderRecord, pending: Option<&PendingRow>| {
            operation_of(&Entities::default(), folder, pending).map(|op| (op.label, op.phase))
        };
        assert_eq!(
            phase(&busy, Some(&pending)),
            Some(("feat".to_owned(), OperationPhase::Running))
        );
        let failed = OperationPhase::Failed {
            reason: "no provider".into(),
        };
        assert_eq!(
            phase(&folder("feat"), Some(&pending)),
            Some(("New thread".to_owned(), failed))
        );
        assert_eq!(phase(&folder("feat"), None), None);
    }

    #[test]
    fn a_failed_folder_shows_the_reason_of_its_threads_latest_attempt() {
        let pending = PendingRow {
            id: "t".into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: Some("branch exists".into()),
            operation: Some("op".into()),
        };
        let mut failed = folder("feat");
        failed.state.kind = FolderStateKind::Failed;
        failed.state.reason = "no such base".into();
        let shown = |pending: Option<&PendingRow>| {
            operation_of(&Entities::default(), &failed, pending).map(|op| (op.label, op.phase))
        };
        let reason = |reason: &str| {
            let reason = reason.to_owned();
            Some(("feat".to_owned(), OperationPhase::Failed { reason }))
        };
        assert_eq!(shown(Some(&pending)), reason("branch exists"));
        assert_eq!(shown(None), reason("no such base"));
    }

    #[test]
    fn a_cancelled_operation_is_no_longer_offered_for_cancel() {
        let mut busy = folder("feat");
        busy.state.kind = FolderStateKind::Busy;
        busy.state.operation = "op".into();
        let mut store = Entities::default();
        let record = OperationRecord {
            state: OperationState::Cancelled,
            ..OperationRecord::default()
        };
        store.operations.put("op", 1, record);
        let id = operation_of(&store, &busy, None).and_then(|shown| shown.id);
        assert_eq!(id, None);
    }

    #[test]
    fn only_a_busy_folder_names_the_operation_it_is_busy_with() {
        let cases = [
            (FolderStateKind::Busy, "op", Some(OperationId::from("op"))),
            (FolderStateKind::Busy, "", None),
            (FolderStateKind::Failed, "op", None),
        ];
        for (kind, operation, expected) in cases {
            let mut held = folder("feat");
            held.state.kind = kind;
            held.state.operation = operation.into();
            let id = operation_of(&Entities::default(), &held, None).and_then(|shown| shown.id);
            assert_eq!(id, expected, "{operation}");
        }
    }
}
