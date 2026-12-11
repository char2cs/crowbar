use daemonapi::Call;
use serde_json::{Value, json};
use sidebar::ProjectId;

use crate::live::HostSlot;
use crate::live::PlanError;
use crate::live::State;
use crate::plan::Plan;
use crate::plan::after::After;
use crate::plan::removal::{Removal, Taken};
use crate::reads::host_of;
use crate::rows::pending as pending_rows;
use crate::rows::target::Kind;
use crate::rows::target::{Target, resolve};

pub(crate) fn locate(
    state: &State,
    row: &str,
) -> Result<(Target, String), PlanError> {
    let target = resolve(state, row).ok_or(PlanError::RowNotLoaded)?;
    let host = host_of(state, &target.project)
        .map(|slot| slot.spec.id.clone())
        .ok_or(PlanError::SpaceNotLoaded)?;
    Ok((target, host))
}

pub(crate) fn rename(
    state: &State,
    (row, name): (&str, &str),
) -> Result<Plan, PlanError> {
    let (target, host) = locate(state, row)?;
    let project = &target.project;
    let call = match &target.kind {
        Kind::Folder => Call::patch(daemonapi::Route::folder(project, row)).json(named(name)),
        Kind::RepoHeader { .. } => {
            Call::patch(daemonapi::Route::folder(project, &target.repo)).json(named(name))
        },
        _ => Call::post(format!(
            "{}/rename",
            daemonapi::Route::thread(project, target.chat()?)
        ))
        .json(json!({"title": name})),
    };
    Ok(Plan::of(&host, vec![call]))
}

pub(crate) fn remove(
    state: &State,
    removal: Removal,
) -> Result<Plan, PlanError> {
    let row = removal.row().as_str();
    let (target, host) = locate(state, row)?;
    let project = &target.project;
    let (call, after) = match &target.kind {
        Kind::Folder => (
            Call::delete(daemonapi::Route::folder(project, row)),
            After::Nothing,
        ),
        Kind::RepoHeader { .. } => (
            Call::delete(daemonapi::Route::folder(project, &target.repo))
                .idempotent(&daemonapi::Uuid::random().to_string()),
            After::Nothing,
        ),
        _ => chat_delete(state, &target)?,
    };
    let call = if_consented(call, &removal);
    Ok(Plan::of(&host, vec![call]).removing(removal).then(after))
}

fn chat_delete(
    state: &State,
    target: &Target,
) -> Result<(Call, After), PlanError> {
    let chat = target.chat()?;
    let taken = Taken::before(state, (&target.project, chat));
    Ok((
        Call::delete(daemonapi::Route::thread(&target.project, chat)),
        After::AnnounceTaken(taken),
    ))
}

fn if_consented(
    call: Call,
    removal: &Removal,
) -> Call {
    if !removal.discards_work() {
        return call;
    }
    call.discarding_work()
}

fn named(name: &str) -> Value {
    json!({"name": name})
}

pub(crate) fn rename_project(
    state: &State,
    (project, name): (&ProjectId, &str),
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let call = Call::patch(daemonapi::Route::space(project.as_str())).json(named(name));
    Ok(Plan::of(&slot.spec.id, vec![call]))
}

pub(crate) fn remove_project(
    state: &State,
    project: &ProjectId,
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let call = Call::delete(daemonapi::Route::space(project.as_str()))
        .idempotent(&daemonapi::Uuid::random().to_string());
    Ok(Plan::of(&slot.spec.id, vec![call]))
}

pub(crate) fn retry(
    state: &State,
    row: &str,
) -> Result<Plan, PlanError> {
    let (target, host) = locate(state, row)?;
    let path = format!("{}/retry", daemonapi::Route::folder(&target.project, row));
    let call = Call::post(path).idempotent(&daemonapi::Uuid::random().to_string());
    Ok(Plan::of(&host, vec![call]))
}

pub(crate) fn cancel_move(
    state: &State,
    row: &str,
) -> Result<Plan, PlanError> {
    let (target, host) = locate(state, row)?;
    let path = format!(
        "{}/move/cancel",
        daemonapi::Route::thread(&target.project, target.chat()?)
    );
    Ok(Plan::of(&host, vec![Call::post(path)]))
}

pub(crate) fn dismiss(
    state: &State,
    row: &str,
) -> Result<Plan, PlanError> {
    if state.local_rows.iter().any(|held| held.id == row) {
        let mut plan = Plan::of("", Vec::new());
        plan.dropping = Some(row.to_owned());
        return Ok(plan);
    }
    state
        .hosts
        .iter()
        .find_map(|slot| dismissal(slot, row))
        .ok_or(PlanError::NothingToDismiss)
}

fn dismissal(
    slot: &HostSlot,
    row: &str,
) -> Option<Plan> {
    let operation = pending_rows::of(&slot.store)
        .into_iter()
        .find(|held| held.id == row)
        .and_then(|held| held.operation)?;
    Some(Plan::of(
        &slot.spec.id,
        vec![Call::delete(format!("/v1/operations/{operation}"))],
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::live::PendingRow;
    use crate::test_support::state;
    use sidebar::{ProjectId, RowId};

    fn discards(
        state: &State,
        removal: Removal,
    ) -> bool {
        let plan = remove(state, removal).unwrap();
        plan.calls[0]
            .headers
            .iter()
            .any(|(name, _)| name == "crowbar-discard-work")
    }

    fn sent(plan: &Plan) -> (&str, &str) {
        (plan.calls[0].method, plan.calls[0].path.as_str())
    }

    #[test]
    fn a_rename_names_the_folder_the_repo_or_the_thread_its_row_stands_for() {
        let (state, _) = state();
        let cases = [
            ("f", "PATCH", "/v1/spaces/p/folders/f"),
            ("rdo", "PATCH", "/v1/spaces/p/folders/r"),
            ("t", "POST", "/v1/spaces/p/threads/t/rename"),
            ("bo", "POST", "/v1/spaces/p/threads/bo/rename"),
            ("b", "POST", "/v1/spaces/p/threads/bo/rename"),
        ];
        for (row, method, path) in cases {
            let plan = rename(&state, (row, "new")).unwrap();
            assert_eq!(sent(&plan), (method, path), "{row}");
        }
        let body = rename(&state, ("t", "new")).unwrap().calls[0].body.clone();
        assert_eq!(body.unwrap()["title"], "new");
        assert!(rename(&state, ("ghost", "new")).is_err());
    }

    #[test]
    fn a_removal_deletes_the_folder_or_thread_and_only_consent_discards_work() {
        let (state, _) = state();
        let cases = [
            ("f", "/v1/spaces/p/folders/f"),
            ("rdo", "/v1/spaces/p/folders/r"),
            ("t", "/v1/spaces/p/threads/t"),
        ];
        for (row, path) in cases {
            let plan = remove(&state, Removal::KeepWork(RowId::from(row))).unwrap();
            assert_eq!(sent(&plan), ("DELETE", path), "{row}");
        }
        let first = discards(&state, Removal::KeepWork(RowId::from("t")));
        assert!(!first, "the first delete keeps work at risk");
        let consented = discards(&state, Removal::DiscardWork(RowId::from("t")));
        assert!(consented, "the confirmed delete discards it");
        let folder = remove(&state, Removal::KeepWork(RowId::from("f"))).unwrap();
        assert_eq!(folder.calls[0].headers.len(), 0);
        let repo = remove(&state, Removal::KeepWork(RowId::from("rdo"))).unwrap();
        assert_eq!(repo.calls[0].headers[0].0, "idempotency-key");
    }

    #[test]
    fn a_space_is_renamed_and_deleted_under_its_own_route() {
        let (state, _) = state();
        let project = ProjectId::from("p");
        let renamed = rename_project(&state, (&project, "Web")).unwrap();
        assert_eq!(sent(&renamed), ("PATCH", "/v1/spaces/p"));
        let removed = remove_project(&state, &project).unwrap();
        assert_eq!(sent(&removed), ("DELETE", "/v1/spaces/p"));
        assert_eq!(removed.calls[0].headers[0].0, "idempotency-key");
        let gone = ProjectId::from("gone");
        assert!(remove_project(&state, &gone).is_err());
    }

    #[test]
    fn a_retry_posts_the_folder_retry_route_under_a_minted_operation_id() {
        let (state, _) = state();
        let plan = retry(&state, "b").unwrap();
        assert_eq!(sent(&plan), ("POST", "/v1/spaces/p/folders/b/retry"));
        let (name, key) = &plan.calls[0].headers[0];
        assert_eq!(name, "idempotency-key");
        assert_ne!(key, "");
        assert!(retry(&state, "ghost").is_err());
    }

    #[test]
    fn cancelling_a_move_posts_to_the_thread_that_is_moving() {
        let (state, _) = state();
        let plan = cancel_move(&state, "bo").unwrap();
        assert_eq!(sent(&plan), ("POST", "/v1/spaces/p/threads/bo/move/cancel"));
        assert!(cancel_move(&state, "f").is_err());
    }

    #[test]
    fn dismissing_a_local_row_sends_nothing_and_an_unknown_one_is_an_error() {
        let (mut state, _) = state();
        state.add_local(PendingRow {
            id: "x".into(),
            label: "New".into(),
            project: "p".into(),
            scope: String::new(),
            parent: String::new(),
            failure: None,
            operation: None,
        });
        let plan = dismiss(&state, "x").unwrap();
        assert_eq!(plan.calls.len(), 0);
        assert_eq!(plan.dropping.as_deref(), Some("x"));
        assert!(dismiss(&state, "other").is_err());
    }
}
