mod chat_drop;
mod dropped;
mod folder_drop;
mod levels;
mod placement;
mod slot;

use sidebar::{DropMode, Row};

use crate::model::live::Entities;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::mutation::relocate::dropped::Dropped;
use crate::model::sidebar::plan::mutation::relocate::levels::Levels;
use crate::model::sidebar::plan::mutation::relocate::placement::{slot_at_the_top, slot_for};
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::owner_of::folder_of;
use crate::model::sidebar::reads::{active_project, host_of, recorded_rows, tree};
use crate::model::sidebar::rows::spaces::target::resolve;

pub(crate) fn drop_row(
    state: &State,
    (row, target): (&str, &str),
    mode: DropMode,
) -> Result<Plan, PlanError> {
    let project = active_project(state).ok_or(PlanError::NoSpaceOpen)?;
    let mut drawn = tree(state, &project).rows;
    let mut recorded = recorded_rows(state, &project);
    let held = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let view = state.intents.view(held);
    for rows in [&mut drawn, &mut recorded] {
        rows.retain(|row| has_place(&view, row) || row.id.as_str() == target);
    }
    let rows = Levels {
        drawn: &drawn,
        recorded: &recorded,
    };
    let is_space = target == project.as_str();
    let at_the_top = || is_space.then(|| slot_at_the_top(rows, row)).flatten();
    let slot = slot_for(rows, (row, target), mode).or_else(at_the_top);
    let slot = slot.ok_or(PlanError::CannotGoThere)?;
    let dropped = Dropped {
        project: &project,
        rows: &drawn,
        row,
    };
    let plan = place(state, &dropped, &slot)?;
    Ok(plan.then(After::Reveal(row.to_owned())))
}

fn has_place(
    view: &Entities,
    row: &Row,
) -> bool {
    let id = row.id.as_str();
    let recorded = view.threads.get(id).is_some() || folder_of(view, id).is_some();
    row.operation.is_none() || recorded
}

fn place(
    state: &State,
    dropped: &Dropped<'_>,
    slot: &Slot,
) -> Result<Plan, PlanError> {
    if let Some(plan) = folder_drop::plan(state, dropped, slot) {
        return plan;
    }
    let moved = resolve(state, dropped.row).ok_or(PlanError::RowNotLoaded)?;
    chat_drop::plan(state, &moved, slot)
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::{Value, json};
    use sidebar::{Operation, OperationPhase, RowKind};

    use super::*;
    use crate::test_support::state;

    const FOLDERS: &str = "/v1/spaces/p/folders/f";

    fn sent(
        state: &State,
        (row, target): (&str, &str),
        mode: DropMode,
    ) -> (String, Value) {
        let plan = drop_row(state, (row, target), mode).unwrap();
        let call = &plan.calls[0];
        let mut body = call.body.clone().unwrap_or_default();
        if let Some(sent) = body.as_object_mut() {
            sent.remove("requestId");
            sent.remove("following");
        }
        (call.path.clone(), body)
    }

    fn a_thread_dropped_into_a_folder_of_another_workspace_moves_there() {
        let (state, _) = state();
        let (path, body) = sent(&state, ("t", "f"), DropMode::Into);
        assert_eq!(path, "/v1/spaces/p/threads/t/placement");
        let want = json!({"parentId": "f", "index": 0});
        assert_eq!(body, want);
    }

    fn a_thread_dropped_beside_a_folder_is_filed_under_that_folders_parent() {
        let (state, _) = state();
        let (_, body) = sent(&state, ("t", "f"), DropMode::After);
        let want = json!({"parentId": "rdo", "index": 1});
        assert_eq!(body, want);
    }

    fn a_thread_moved_to_the_space_leaves_every_folder() {
        let (state, _) = state();
        let (path, body) = sent(&state, ("t", "p"), DropMode::Into);
        assert_eq!(path, "/v1/spaces/p/threads/t/placement");
        assert_eq!(body, json!({"parentId": "", "index": 2}));
    }

    fn a_waiting_thread_dropped_where_it_works_is_placed_there() {
        let (mut state, _) = state();
        let data = json!({"thread": "t", "spaceId": "p", "folderId": "b", "parentThreadId": "bo",
            "movingTo": {"folderId": "f", "order": 0}});
        state.apply("local", thread("t", data));
        let (path, body) = sent(&state, ("t", "bo"), DropMode::Into);
        assert_eq!(path, "/v1/spaces/p/threads/t/placement");
        assert_eq!(body, json!({"parentId": "bo", "index": 0}));
    }

    fn a_drop_counts_the_rows_that_are_there_and_not_those_that_wait() {
        type Drop = (&'static str, DropMode, &'static str, usize);
        const DROPS: [Drop; 9] = [
            ("g2", DropMode::After, "g", 2),
            ("g2", DropMode::Before, "g", 1),
            ("g", DropMode::Into, "g", 3),
            ("h1", DropMode::Before, "h", 0),
            ("g1", DropMode::Before, "h", 1),
            ("g1", DropMode::After, "h", 1),
            ("h2", DropMode::After, "h", 3),
            ("late", DropMode::Before, "h", 3),
            ("late", DropMode::After, "h", 4),
        ];
        let state = two_folders_with_waiting_threads();
        for (target, mode, parent, index) in DROPS {
            let (_, body) = sent(&state, ("t", target), mode);
            let want = json!({"parentId": parent, "index": index});
            assert_eq!(body, want, "{mode:?} {target}");
        }
    }

    fn two_folders_with_waiting_threads() -> State {
        let (mut state, _) = state();
        let folder = |id: &str| json!({"id": id, "spaceId": "p", "style": {"label": id}});
        state.apply("local", record(("folder", "g"), folder("g")));
        state.apply("local", record(("folder", "h"), folder("h")));
        let to = |order: usize| json!({"folderId": "h", "order": order});
        let threads = [
            ("g1", "g", 0, to(1)),
            ("g2", "g", 1, Value::Null),
            ("g3", "g", 2, Value::Null),
            ("h1", "h", 0, Value::Null),
            ("h2", "h", 1, Value::Null),
            ("late", "f", 0, to(2)),
        ];
        for (id, folder, order, to) in threads {
            let place = json!({"folderId": folder, "order": order, "movingTo": to});
            state.apply("local", thread(id, in_space(id, place)));
        }
        state
    }

    fn in_space(
        id: &str,
        mut place: Value,
    ) -> Value {
        place["thread"] = json!(id);
        place["spaceId"] = json!("p");
        place
    }

    fn thread(
        id: &str,
        data: Value,
    ) -> Frame {
        record(("thread", id), data)
    }

    fn record(
        (kind, id): (&str, &str),
        data: Value,
    ) -> Frame {
        Frame::Entity {
            scope: "space:p".into(),
            kind: kind.into(),
            id: id.into(),
            v: 2,
            data: Some(data),
            gone: false,
        }
    }

    fn a_folder_reordered_where_it_is_sends_only_its_order() {
        let (state, _) = state();
        let (path, body) = sent(&state, ("f", "bo"), DropMode::After);
        assert_eq!(path, FOLDERS);
        assert_eq!(body, json!({"order": 1}));
    }

    fn a_drop_shows_where_the_row_went_once_the_daemon_takes_it() {
        let (state, _) = state();
        let plan = drop_row(&state, ("t", "f"), DropMode::Into).unwrap();
        assert_eq!(plan.after, After::Reveal("t".into()));
    }

    fn a_thread_that_failed_to_start_still_holds_its_place() {
        let (mut state, _) = state();
        let before = sent(&state, ("t", "bo"), DropMode::After);
        fail_the_start_of(&mut state, "bo");
        assert_eq!(sent(&state, ("t", "bo"), DropMode::After), before);
    }

    fn fail_the_start_of(
        state: &mut State,
        thread: &str,
    ) {
        let data = json!({"id": "op", "kind": "thread.create", "state": "failed",
            "spaceId": "p", "threadId": thread, "label": "New chat"});
        let frame = Frame::Entity {
            scope: "operations".into(),
            kind: "operation".into(),
            id: "op".into(),
            v: 1,
            data: Some(data),
            gone: false,
        };
        state.apply("local", frame);
        let project = active_project(state).expect("a space");
        let rows = tree(state, &project).rows;
        let failed = rows.iter().find(|row| row.id.as_str() == thread);
        assert!(failed.is_some_and(|row| row.operation.is_some()));
    }

    fn a_thread_that_owns_a_folder_still_holds_its_place() {
        let (mut state, _) = state();
        let data = json!({"id": "w", "spaceId": "p", "forThread": "wt"});
        let frame = Frame::Entity {
            scope: "space:p".into(),
            kind: "folder".into(),
            id: "w".into(),
            v: 1,
            data: Some(data),
            gone: false,
        };
        state.apply("local", frame);
        let project = active_project(&state).expect("a space");
        let held = host_of(&state, project.as_str()).expect("a host");
        let mut row = Row::new("wt", RowKind::Folder, 0, "worktree");
        row.operation = Some(Operation {
            label: "worktree".into(),
            phase: OperationPhase::Running,
            id: None,
            detail: None,
            dismissible: true,
        });
        assert!(has_place(&state.intents.view(held), &row));
    }

    const CASES: [fn(); 9] = [
        a_thread_moved_to_the_space_leaves_every_folder,
        a_waiting_thread_dropped_where_it_works_is_placed_there,
        a_drop_counts_the_rows_that_are_there_and_not_those_that_wait,
        a_thread_that_owns_a_folder_still_holds_its_place,
        a_thread_that_failed_to_start_still_holds_its_place,
        a_thread_dropped_into_a_folder_of_another_workspace_moves_there,
        a_thread_dropped_beside_a_folder_is_filed_under_that_folders_parent,
        a_folder_reordered_where_it_is_sends_only_its_order,
        a_drop_shows_where_the_row_went_once_the_daemon_takes_it,
    ];

    #[test]
    fn a_drop_is_planned_as_develop_plans_it() {
        for case in CASES {
            case();
        }
    }
}
