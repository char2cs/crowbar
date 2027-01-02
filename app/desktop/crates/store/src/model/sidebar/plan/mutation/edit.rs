use daemonapi::Call;
use serde_json::{Value, json};
use sidebar::RowId;

use crate::model::live::HostSlot;
use crate::model::live::Intent;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::mutation::taken::Taken;
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::rows::spaces::kind::Kind;
use crate::model::sidebar::rows::spaces::space_operation;
use crate::model::sidebar::rows::spaces::target::{Target, resolve};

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
    let (call, intent) = renamed(&target, name)?;
    Ok(Plan::of(&host, vec![call]).intending(intent))
}

fn renamed(
    target: &Target,
    name: &str,
) -> Result<(Call, Intent), PlanError> {
    let project = &target.project;
    let (name, id) = (name.to_owned(), target.id.clone());
    Ok(match &target.kind {
        Kind::Folder => (
            Call::patch(daemonapi::Route::folder(project, &id)).json(named(&name)),
            Intent::FolderNamed { folder: id, name },
        ),
        Kind::Chat => (
            Call::post(format!(
                "{}/rename",
                daemonapi::Route::thread(project, target.chat()?)
            ))
            .json(json!({"title": name})),
            Intent::ThreadNamed { thread: id, name },
        ),
    })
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
            Call::delete(daemonapi::Route::folder(project, &target.id)),
            After::Nothing,
        ),
        Kind::Chat => chat_delete(state, &target)?,
    };
    let named = call.idempotent(&daemonapi::Uuid::random().to_string());
    Ok(Plan::of(&host, vec![named])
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

pub(crate) fn cancel_move(
    state: &State,
    row: &str,
) -> Result<Plan, PlanError> {
    let (target, host) = locate(state, row)?;
    let thread = target.chat()?;
    let path = format!(
        "{}/move/cancel",
        daemonapi::Route::thread(&target.project, thread)
    );
    let intent = Intent::MoveCancelled {
        thread: thread.to_owned(),
    };
    Ok(Plan::of(&host, vec![Call::post(path)]).intending(intent))
}

pub(crate) fn dismiss(
    state: &State,
    row: &str,
) -> Result<Plan, PlanError> {
    space_operation::dismissed_by(state, row)
        .map(|(slot, operation)| dismissal(state, (slot, operation), row))
        .or_else(|| local_dismissal(state, row))
        .ok_or(PlanError::NothingToDismiss)
}

fn local_dismissal(
    state: &State,
    row: &str,
) -> Option<Plan> {
    let mut plan = Plan::of("", Vec::new());
    plan.dropping = Some(row.to_owned());
    state.holds_row(row).then_some(plan)
}

fn dismissal(
    state: &State,
    (slot, operation): (&HostSlot, String),
    row: &str,
) -> Plan {
    let mut plan = Plan::of(
        &slot.spec.id,
        vec![Call::delete(format!("/v1/operations/{operation}"))],
    )
    .intending(Intent::Dismissed { operation });
    plan.dropping = state.holds_row(row).then(|| row.to_owned());
    plan
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::PendingRow;
    use crate::test_support::state;

    fn sent(plan: &Plan) -> (&str, &str) {
        (plan.calls[0].method, plan.calls[0].path.as_str())
    }

    #[test]
    fn a_failed_space_operation_is_dismissed_by_its_own_id() {
        let (mut state, _) = state();
        let frame = r#"{"t":"entity","scope":"operations","kind":"operation","id":"sp","v":1,"data":{"id":"sp","kind":"space.delete","state":"failed","spaceId":"p"}}"#;
        state.apply("local", daemonapi::Frame::decode(frame).unwrap());
        let plan = dismiss(&state, "sp").unwrap();
        assert_eq!(sent(&plan), ("DELETE", "/v1/operations/sp"));
    }

    #[test]
    fn a_rename_names_the_folder_or_the_thread_its_row_stands_for() {
        let (state, _) = state();
        let cases = [
            ("f", "PATCH", "/v1/spaces/p/folders/f"),
            ("rdo", "PATCH", "/v1/spaces/p/folders/r"),
            ("t", "POST", "/v1/spaces/p/threads/t/rename"),
            ("bo", "POST", "/v1/spaces/p/threads/bo/rename"),
        ];
        for (row, method, path) in cases {
            let plan = rename(&state, (row, "new")).unwrap();
            assert_eq!(sent(&plan), (method, path), "{row}");
        }
        let body = rename(&state, ("t", "new")).unwrap().calls[0].body.clone();
        assert_eq!(body.unwrap()["title"], "new");
        assert!(rename(&state, ("ghost", "new")).is_err());
    }

    #[tokio::test]
    async fn an_owned_folder_is_renamed_under_its_own_route_even_if_its_owner_declares_a_rename() {
        let (state, extensions) = crate::test_support::git_owned_state();
        extensions.connect().await.unwrap();
        let plan = rename(&state, ("f", "new")).unwrap();
        assert_eq!(sent(&plan), ("PATCH", "/v1/spaces/p/folders/f"));
        assert_eq!(plan.calls[0].body, Some(serde_json::json!({"name": "new"})));
    }

    #[test]
    fn a_removal_deletes_the_folder_or_thread_under_its_owner_route_and_its_own_record() {
        let (state, _) = state();
        let cases = [
            ("f", "/v1/spaces/p/folders/f"),
            ("rdo", "/v1/spaces/p/folders/r"),
            ("t", "/v1/spaces/p/threads/t"),
        ];
        for (row, path) in cases {
            let plan = remove(&state, &RowId::from(row)).unwrap();
            assert_eq!(sent(&plan), ("DELETE", path), "{row}");
            assert!(plan.calls[0].operation().is_some(), "{row} is recorded");
        }
    }

    #[test]
    fn cancelling_a_move_posts_to_the_thread_that_is_moving() {
        let (state, _) = state();
        let plan = cancel_move(&state, "bo").unwrap();
        assert_eq!(sent(&plan), ("POST", "/v1/spaces/p/threads/bo/move/cancel"));
        assert!(cancel_move(&state, "f").is_err());
    }

    #[test]
    fn one_dismiss_removes_a_create_both_the_shell_and_the_daemon_refused() {
        let (mut state, _) = state();
        state.add_local(PendingRow {
            id: "x".into(),
            label: "New".into(),
            project: "p".into(),
            parent: String::new(),
            failure: Some("refused".into()),
            operation: None,
        });
        let failed = json!({"id": "op", "kind": "thread.create", "state": "failed",
            "spaceId": "p", "threadId": "x", "label": "New"});
        let failed = serde_json::from_value(failed).unwrap();
        state.hosts[0].store.operations.put("op", 1, failed);
        let plan = dismiss(&state, "x").unwrap();
        assert_eq!(sent(&plan), ("DELETE", "/v1/operations/op"));
        assert_eq!(plan.dropping.as_deref(), Some("x"));
    }

    #[test]
    fn dismissing_a_local_row_sends_nothing_and_an_unknown_one_is_an_error() {
        let (mut state, _) = state();
        state.add_local(PendingRow {
            id: "x".into(),
            label: "New".into(),
            project: "p".into(),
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
