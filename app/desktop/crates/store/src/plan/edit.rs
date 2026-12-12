use daemonapi::Call;
use serde_json::{Value, json};
use sidebar::{ProjectId, RowId};

use crate::extensions::{ActionCall, ActionOrigin};
use crate::live::HostSlot;
use crate::live::PlanError;
use crate::live::State;
use crate::plan::Plan;
use crate::plan::after::After;
use crate::plan::removal::Taken;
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
        Kind::Folder => folder_rename(state, &target, row, name),
        Kind::RepoHeader { .. } => folder_rename(state, &target, &target.repo, name),
        _ => Call::post(format!(
            "{}/rename",
            daemonapi::Route::thread(project, target.chat()?)
        ))
        .json(json!({"title": name})),
    };
    Ok(Plan::of(&host, vec![call]))
}

fn folder_rename(
    state: &State,
    target: &Target,
    folder: &str,
    name: &str,
) -> Call {
    owner_rename(state, (&target.project, folder), name).unwrap_or_else(|| {
        Call::patch(daemonapi::Route::folder(&target.project, folder)).json(named(name))
    })
}

fn owner_rename(
    state: &State,
    (project, folder): (&str, &str),
    name: &str,
) -> Option<Call> {
    let slot = host_of(state, project)?;
    let owner = slot.store.folders.get(folder)?.owner.as_str();
    let action = slot.extensions.folder_rename(owner)?;
    let call = ActionCall {
        extension: owner.to_owned(),
        action,
        values: Some(named(name)),
        origin: ActionOrigin::User,
    };
    Some(call.call())
}

pub(crate) fn remove(
    state: &State,
    removal: &RowId,
) -> Result<Plan, PlanError> {
    let row = removal.as_str();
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
    Ok(Plan::of(&host, vec![call])
        .removing(removal.clone())
        .then(after))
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

    fn git_owned_state() -> (State, std::sync::Arc<crate::extensions::HostExtensions>) {
        let client = daemonapi::Client::new(
            crate::test_support::git_daemon(),
            crate::test_support::local(),
        );
        let spec = crate::live::HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let slot = crate::test_support::slot_on(spec, client);
        let extensions = std::sync::Arc::clone(&slot.extensions);
        let mut state = State::new(vec![slot]);
        apply_all(&mut state, crate::test_support::frames());
        let owned = daemonapi::Frame::Entity {
            scope: "spaces".into(),
            kind: "folder".into(),
            id: "f".into(),
            v: 2,
            data: serde_json::from_str(
                r#"{"id":"f","projectId":"p","repoId":"r","name":"Stuff","owner":"git"}"#,
            )
            .ok(),
            gone: false,
        };
        state.apply("local", owned);
        (state, extensions)
    }

    fn apply_all(
        state: &mut State,
        frames: Vec<daemonapi::Frame>,
    ) {
        for frame in frames {
            state.apply("local", frame);
        }
    }

    #[tokio::test]
    async fn an_owned_folder_is_renamed_through_its_owners_declared_action() {
        let (state, extensions) = git_owned_state();
        let direct = rename(&state, ("f", "new")).unwrap();
        assert_eq!(sent(&direct), ("PATCH", "/v1/spaces/p/folders/f"));
        extensions.connect().await.unwrap();
        let handed = rename(&state, ("f", "new")).unwrap();
        assert_eq!(sent(&handed), ("POST", "/v1/ext/git/action"));
        let wanted = json!({"id": "git.rename", "origin": "user", "values": {"name": "new"}});
        assert_eq!(handed.calls[0].body, Some(wanted));
    }

    #[test]
    fn a_removal_deletes_the_folder_or_thread_under_its_owner_route() {
        let (state, _) = state();
        let cases = [
            ("f", "/v1/spaces/p/folders/f"),
            ("rdo", "/v1/spaces/p/folders/r"),
            ("t", "/v1/spaces/p/threads/t"),
        ];
        for (row, path) in cases {
            let plan = remove(&state, &RowId::from(row)).unwrap();
            assert_eq!(sent(&plan), ("DELETE", path), "{row}");
        }
        let folder = remove(&state, &RowId::from("f")).unwrap();
        assert_eq!(folder.calls[0].headers.len(), 0);
        let repo = remove(&state, &RowId::from("rdo")).unwrap();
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
