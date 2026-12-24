mod chat_drop;
mod dropped;
mod folder_drop;
mod placement;
mod slot;

use sidebar::DropMode;

use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::mutation::relocate::dropped::Dropped;
use crate::model::sidebar::plan::mutation::relocate::placement::slot_for;
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::{active_project, tree};
use crate::model::sidebar::rows::spaces::target::resolve;

pub(crate) fn drop_row(
    state: &State,
    (row, target): (&str, &str),
    mode: DropMode,
) -> Result<Plan, PlanError> {
    let project = active_project(state).ok_or(PlanError::NoSpaceOpen)?;
    let mut rows = tree(state, &project).rows;
    rows.retain(|row| row.operation.is_none());
    let slot = slot_for(&rows, (row, target), mode).ok_or(PlanError::CannotGoThere)?;
    let dropped = Dropped {
        project: &project,
        rows: &rows,
        row,
    };
    let plan = place(state, &dropped, &slot)?;
    Ok(plan.then(After::Reveal(row.to_owned())))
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
    use serde_json::{Value, json};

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

    const CASES: [fn(); 4] = [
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
