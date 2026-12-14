use sidebar::{Command, ModalClose, RowId};

use crate::extensions::{ActionCall, ActionOrigin, ActionTarget, ModalOpening};
use crate::live::PlanError;
use crate::live::State;
use crate::plan::Plan;
use crate::plan::edit::locate;
use crate::rows::target::Kind;

const KEEP: &str = "keep-work-at-risk";

pub(crate) fn run(
    state: &State,
    command: &Command,
) -> Result<Plan, PlanError> {
    match command {
        Command::RunRowAction {
            row,
            extension,
            action,
        } => planned(state, row, call_of((extension, action), None)),
        Command::RunHeldRowAction {
            row,
            extension,
            action,
        } => {
            let held = ActionCall {
                operation: Some(daemonapi::Uuid::random().to_string()),
                consent: Some(KEEP.to_owned()),
                resume_consent: Some(KEEP.to_owned()),
                ..call_of((extension, action), None)
            };
            Ok(planned(state, row, held)?.removing(row.clone()))
        },
        Command::CloseModal(close) => {
            let ModalClose {
                row,
                extension,
                action,
                operation,
                values,
                consent,
                resume_consent,
            } = &**close;
            let consent = consent.clone().unwrap_or_else(|| KEEP.to_owned());
            let closed = ActionCall {
                operation: Some(operation.clone()),
                resume_consent: Some(resume_consent.clone().unwrap_or_else(|| consent.clone())),
                consent: Some(consent),
                ..call_of((extension, action), values.clone())
            };
            Ok(planned(state, row, closed)?.removing(row.clone()))
        },
        other => Err(PlanError::NotADataCommand(format!("{other:?}"))),
    }
}

fn call_of(
    (extension, action): (&str, &str),
    values: Option<serde_json::Value>,
) -> ActionCall {
    ActionCall {
        extension: extension.to_owned(),
        action: action.to_owned(),
        values,
        origin: ActionOrigin::User,
        target: ActionTarget::default(),
        operation: None,
        consent: None,
        resume_consent: None,
    }
}

fn planned(
    state: &State,
    row: &RowId,
    call: ActionCall,
) -> Result<Plan, PlanError> {
    let (target, host) = target_of(state, row)?;
    let call = ActionCall { target, ..call };
    Ok(Plan::of(&host, vec![call.call()]))
}

pub(crate) fn opening(
    state: &State,
    (row, extension, action): (&RowId, &str, &str),
) -> Result<Option<ModalOpening>, String> {
    let (target, host) = target_of(state, row).map_err(|error| error.to_string())?;
    let Some(slot) = state.hosts.iter().find(|slot| slot.spec.id == host) else {
        return Ok(None);
    };
    let entries = slot.extensions.entries();
    ModalOpening::declared(&entries, (extension, action), &target)
        .map_err(|error| error.to_string())
}

pub(crate) fn target_of(
    state: &State,
    row: &RowId,
) -> Result<(ActionTarget, String), PlanError> {
    let (target, host) = locate(state, row.as_str())?;
    let (folder, thread) = match &target.kind {
        Kind::Folder => (Some(target.id.clone()), None),
        _ => (None, target.chat().ok().map(str::to_owned)),
    };
    let ids = ActionTarget {
        space: Some(target.project.clone()),
        folder,
        thread,
    };
    Ok((ids, host))
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use sidebar::RowId;

    use super::*;
    use crate::test_support::state;

    fn run_on(row: &str) -> Result<Plan, PlanError> {
        let (state, _) = state();
        run(
            &state,
            &Command::RunRowAction {
                row: RowId::from(row),
                extension: "git".into(),
                action: "git.detach".into(),
            },
        )
    }

    #[test]
    fn a_row_runs_the_owners_action_on_its_folder_or_thread() {
        let cases = [
            ("f", json!({"spaceId": "p", "folderId": "f"})),
            ("t", json!({"spaceId": "p", "threadId": "t"})),
        ];
        for (row, target) in cases {
            let plan = run_on(row).unwrap();
            let call = &plan.calls[0];
            assert_eq!(
                (plan.host.as_str(), call.method, call.path.as_str()),
                ("local", "POST", "/v1/ext/git/action"),
                "{row}"
            );
            let mut wanted = json!({"id": "git.detach", "origin": "user"});
            wanted
                .as_object_mut()
                .unwrap()
                .extend(target.as_object().unwrap().clone());
            assert_eq!(call.body, Some(wanted), "{row}");
        }
        assert!(run_on("ghost").is_err());
    }

    fn close(
        consent: Option<&str>,
        resume: Option<&str>,
    ) -> Command {
        Command::CloseModal(Box::new(ModalClose {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.discard-done".into(),
            operation: "op-1".into(),
            values: Some(json!({"alsoBranch": true})),
            consent: consent.map(str::to_owned),
            resume_consent: resume.map(str::to_owned),
        }))
    }

    #[test]
    fn a_close_posts_the_on_close_action_under_its_operation_with_both_consents() {
        let cases = [
            (None, None, "keep-work-at-risk", "keep-work-at-risk"),
            (
                Some("discard-work-at-risk"),
                None,
                "discard-work-at-risk",
                "discard-work-at-risk",
            ),
            (
                Some("discard-work-at-risk"),
                Some("keep-work-at-risk"),
                "discard-work-at-risk",
                "keep-work-at-risk",
            ),
        ];
        let (state, _) = state();
        for (consent, resume, wanted, resumed) in cases {
            let plan = run(&state, &close(consent, resume)).unwrap();
            let call = &plan.calls[0];
            let key = ("idempotency-key".to_owned(), "op-1".to_owned());
            assert!(call.headers.contains(&key));
            let wanted = json!({
                "id": "git.discard-done", "origin": "user", "values": {"alsoBranch": true},
                "consent": wanted, "resumeConsent": resumed,
                "spaceId": "p", "folderId": "f"
            });
            assert_eq!(call.body, Some(wanted));
            assert_eq!(plan.removal, Some(RowId::from("f")));
        }
    }

    #[test]
    fn a_held_run_is_a_stored_removal_under_a_minted_operation_and_keep_consent() {
        let (state, _) = state();
        let command = Command::RunHeldRowAction {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.discard".into(),
        };
        let plan = run(&state, &command).unwrap();
        let call = &plan.calls[0];
        assert!(
            call.headers
                .iter()
                .any(|(name, key)| name == "idempotency-key" && !key.is_empty())
        );
        let body = call.body.clone().unwrap();
        assert_eq!(body["consent"], "keep-work-at-risk");
        assert_eq!(body["resumeConsent"], "keep-work-at-risk");
        assert_eq!(plan.removal, Some(RowId::from("f")));
        let plain = run_on("f").unwrap();
        assert_eq!(plain.removal, None);
    }
}
