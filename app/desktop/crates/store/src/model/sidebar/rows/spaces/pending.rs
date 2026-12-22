use sidebar::{Operation, OperationId, OperationPhase};

use crate::model::live::Entities;
use crate::model::live::OperationRecord;
use crate::model::live::OperationState;
use crate::model::live::PendingRow;

pub(crate) const THREAD_CREATE: &str = "thread.create";
const PREPARING: &str = "Preparing…";
pub(crate) const NOT_SAID: &str = "the daemon did not say why";

pub(crate) fn of(store: &Entities) -> Vec<PendingRow> {
    creates(store)
        .filter(|op| !op.dismissed)
        .filter_map(row)
        .collect()
}

pub(crate) fn drawn(
    store: &Entities,
    local: &[PendingRow],
) -> Vec<PendingRow> {
    let daemon = of(store);
    let own: Vec<PendingRow> = local
        .iter()
        .filter(|row| outlives_daemon(store, &daemon, row))
        .cloned()
        .collect();
    daemon
        .into_iter()
        .filter(|row| !own.iter().any(|held| held.id == row.id))
        .chain(own.iter().cloned())
        .collect()
}

fn outlives_daemon(
    store: &Entities,
    daemon: &[PendingRow],
    local: &PendingRow,
) -> bool {
    if local.failure.is_some() {
        return !daemon
            .iter()
            .any(|row| row.id == local.id && row.failure.is_some());
    }
    store.threads.get(&local.id).is_none() && !creates(store).any(|op| op.thread_id == local.id)
}

pub(crate) fn operation_shown(row: &PendingRow) -> Operation {
    let (label, phase, id) = match (&row.failure, &row.operation) {
        (Some(reason), operation) => {
            let reason = reason.clone();
            let id = operation.as_deref().map(OperationId::from);
            (row.label.as_str(), OperationPhase::Failed { reason }, id)
        },
        (None, Some(_)) => (PREPARING, OperationPhase::Running, None),
        (None, None) => (row.label.as_str(), OperationPhase::Running, None),
    };
    Operation {
        label: label.to_owned(),
        phase,
        id,
    }
}

fn creates(store: &Entities) -> impl Iterator<Item = &OperationRecord> {
    store
        .operations
        .values()
        .filter(|op| op.kind == THREAD_CREATE && !op.thread_id.is_empty())
}

fn row(op: &OperationRecord) -> Option<PendingRow> {
    let failure = match phase_of(op)? {
        OperationPhase::Running => None,
        OperationPhase::Failed { reason } => Some(reason),
    };
    Some(PendingRow {
        id: op.thread_id.clone(),
        label: op.label.clone(),
        project: op.space_id.clone(),
        parent: op.folder_id.clone(),
        failure,
        operation: Some(op.id.clone()),
    })
}

pub(crate) fn phase_of(op: &OperationRecord) -> Option<OperationPhase> {
    match op.state {
        OperationState::Accepted | OperationState::Running => Some(OperationPhase::Running),
        OperationState::Failed | OperationState::Lapsed => Some(OperationPhase::Failed {
            reason: reason_of(op),
        }),
        OperationState::Succeeded | OperationState::Cancelled | OperationState::Unknown => None,
    }
}

fn reason_of(op: &OperationRecord) -> String {
    op.error
        .as_ref()
        .map_or_else(|| NOT_SAID.to_owned(), |problem| problem.message.clone())
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::{Value, json};

    use super::*;

    fn entity(
        kind: &str,
        id: &str,
        data: Value,
    ) -> Frame {
        Frame::Entity {
            scope: "operations".into(),
            kind: kind.into(),
            id: id.into(),
            v: 1,
            data: Some(data),
            gone: false,
        }
    }

    fn store_with(op: Value) -> Entities {
        let mut store = Entities::default();
        store.apply(entity("operation", "op", op));
        store
    }

    fn create(state: &str) -> Value {
        json!({"id": "op", "kind": "thread.create", "state": state, "spaceId": "p",
            "folderId": "f", "threadId": "c", "label": "New chat"})
    }

    fn local(failure: Option<&str>) -> Vec<PendingRow> {
        vec![PendingRow {
            id: "c".into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: failure.map(str::to_owned),
            operation: None,
        }]
    }

    type Shown = (String, String, Option<String>);

    fn shown(rows: &[PendingRow]) -> Vec<Shown> {
        rows.iter()
            .map(operation_shown)
            .zip(rows)
            .map(|(op, row)| (row.id.clone(), op.label, row.failure.clone()))
            .collect()
    }

    fn a_running_create_is_preparing_at_its_folder() {
        let rows = of(&store_with(create("running")));
        assert_eq!(
            (rows[0].project.as_str(), rows[0].parent.as_str()),
            ("p", "f")
        );
        assert_eq!(shown(&rows), [("c".to_owned(), PREPARING.to_owned(), None)]);
    }

    fn a_failed_create_keeps_the_daemons_reason_or_says_none_was_given() {
        let mut failed = create("failed");
        let silent = of(&store_with(failed.clone()));
        assert_eq!(silent[0].failure.as_deref(), Some(NOT_SAID));
        failed["error"] = json!({"code": "x", "message": "no provider"});
        let said = of(&store_with(failed));
        assert_eq!(said[0].failure.as_deref(), Some("no provider"));
    }

    fn a_finished_or_dismissed_create_is_not_drawn_nor_is_its_local_row() {
        let mut dismissed = create("failed");
        dismissed["dismissed"] = json!(true);
        for op in [create("succeeded"), dismissed] {
            assert_eq!(drawn(&store_with(op), &local(None)), Vec::new());
        }
    }

    fn the_daemons_record_wins_over_a_local_row_but_a_refusal_stays() {
        let store = store_with(create("running"));
        assert_eq!(drawn(&store, &local(None)).len(), 1);
        assert_eq!(drawn(&Entities::default(), &local(None)), local(None));
        let refused = local(Some("refused"));
        assert_eq!(drawn(&Entities::default(), &refused), refused);
        let mut held = Entities::default();
        held.apply(entity("thread", "c", json!({"thread": "c"})));
        assert_eq!(drawn(&held, &local(None)), Vec::new());
    }

    fn a_refusal_and_a_daemon_record_of_one_thread_draw_one_row() {
        let refused = local(Some("refused"));
        let running = drawn(&store_with(create("running")), &refused);
        assert_eq!(running, refused, "the reason is kept");
        let mut failed = create("failed");
        failed["error"] = json!({"code": "x", "message": "no provider"});
        let rows = drawn(&store_with(failed), &refused);
        let reasons: Vec<_> = rows.iter().map(|row| row.failure.as_deref()).collect();
        assert_eq!(reasons, [Some("no provider")]);
    }

    type Drawn = &'static [Option<&'static str>];

    const STATES: [(&str, Drawn); 6] = [
        ("accepted", &[None]),
        ("running", &[None]),
        ("succeeded", &[]),
        ("failed", &[Some("no disk")]),
        ("lapsed", &[Some("no disk")]),
        ("cancelled", &[]),
    ];

    fn drawn_as(state: &str) -> Vec<Option<String>> {
        let mut op = create(state);
        op["error"] = json!({"code": "x", "message": "no disk"});
        of(&store_with(op))
            .into_iter()
            .map(|row| row.failure)
            .collect()
    }

    fn every_state_a_create_can_be_in_is_drawn_or_left_out() {
        for (state, expected) in STATES {
            let wanted: Vec<_> = expected
                .iter()
                .map(|reason| reason.map(str::to_owned))
                .collect();
            assert_eq!(drawn_as(state), wanted, "{state}");
        }
    }

    fn only_a_create_the_daemon_failed_names_its_operation() {
        let named = |rows: &[PendingRow]| {
            let shown = rows.iter().map(|row| operation_shown(row).id);
            shown.collect::<Vec<_>>()
        };
        let failed = of(&store_with(create("failed")));
        let running = of(&store_with(create("running")));
        assert_eq!(named(&failed), [Some(OperationId::from("op"))]);
        assert_eq!(named(&running), [None]);
        assert_eq!(named(&local(Some("refused"))), [None]);
    }

    const CASES: [fn(); 7] = [
        only_a_create_the_daemon_failed_names_its_operation,
        every_state_a_create_can_be_in_is_drawn_or_left_out,
        a_refusal_and_a_daemon_record_of_one_thread_draw_one_row,
        a_running_create_is_preparing_at_its_folder,
        a_failed_create_keeps_the_daemons_reason_or_says_none_was_given,
        a_finished_or_dismissed_create_is_not_drawn_nor_is_its_local_row,
        the_daemons_record_wins_over_a_local_row_but_a_refusal_stays,
    ];

    #[test]
    fn every_create_is_drawn_by_its_state() {
        for case in CASES {
            case();
        }
    }
}
