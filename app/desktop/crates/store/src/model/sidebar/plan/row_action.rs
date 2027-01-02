use sidebar::{Command, ModalClose, RowId};

use crate::extensions::ActionOrigin;
use crate::extensions::declaration::views::entry_view::{EntryView, ROW_SURFACE, shell_opens};
use crate::extensions::{ActionCall, ActionTarget, ModalOpening, RowOpening};
use crate::footer::Mode;
use crate::model::live::{DraftThread, Intent, PlanError, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::plan::execution::owner::owner_retry;
use crate::model::sidebar::plan::execution::owner::owner_target::{ids_of, on_row, target_of};
use crate::model::sidebar::plan::execution::owner::tracked_action::tracked;
use crate::model::sidebar::reads::slot_of;
use crate::model::sidebar::rows::appearance::look::activity_of;
use crate::model::sidebar::rows::spaces::target::Target;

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
        } => run_row(state, row, (extension, action)),
        Command::RunHeldRowAction {
            row,
            extension,
            action,
        } => held(state, row, (extension, action)),
        Command::CloseModal(close) => closed(state, close),
        other => Err(PlanError::NotADataCommand(format!("{other:?}"))),
    }
}

fn run_row(
    state: &State,
    row: &RowId,
    (extension, action): (&str, &str),
) -> Result<Plan, PlanError> {
    asked(state, row, call_of((extension, action), None))
}

fn asked(
    state: &State,
    row: &RowId,
    call: ActionCall,
) -> Result<Plan, PlanError> {
    let (target, _) = target_of(state, row)?;
    let call = ActionCall { target, ..call };
    let plan = planned(state, row, call.clone())?;
    if plan.intent.is_some() {
        return Ok(plan);
    }
    Ok(tracked(state, plan, (&call, Some(row.as_str()))))
}

fn held(
    state: &State,
    row: &RowId,
    (extension, action): (&str, &str),
) -> Result<Plan, PlanError> {
    let call = ActionCall {
        operation: Some(daemonapi::Uuid::random().to_string()),
        consent: Some(KEEP.to_owned()),
        resume_consent: Some(KEEP.to_owned()),
        ..call_of((extension, action), None)
    };
    Ok(planned(state, row, call)?.removing(row.clone()))
}

fn closed(
    state: &State,
    close: &ModalClose,
) -> Result<Plan, PlanError> {
    let named = (close.extension.as_str(), close.action.as_str());
    if !close.holds {
        return asked(state, &close.row, call_of(named, close.values.clone()));
    }
    let consent = close.consent.clone().unwrap_or_else(|| KEEP.to_owned());
    let call = ActionCall {
        operation: Some(close.operation.clone()),
        resume_consent: Some(
            close
                .resume_consent
                .clone()
                .unwrap_or_else(|| consent.clone()),
        ),
        consent: Some(consent),
        ..call_of(named, close.values.clone())
    };
    Ok(planned(state, &close.row, call)?.removing(close.row.clone()))
}

fn call_of(
    (extension, action): (&str, &str),
    values: Option<serde_json::Value>,
) -> ActionCall {
    ActionCall {
        origin: ActionOrigin::User,
        extension: extension.to_owned(),
        action: action.to_owned(),
        values,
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
    let followed = Followed::new(&call.extension, target.space.as_deref());
    let call = ActionCall { target, ..call };
    let plan = retried(state, &host, &call).unwrap_or_else(|| Plan::of(&host, vec![call.call()]));
    Ok(plan.then(After::FollowUp(followed)))
}

fn retried(
    state: &State,
    host: &str,
    call: &ActionCall,
) -> Option<Plan> {
    let slot = slot_of(state, host)?;
    let named = (call.extension.as_str(), call.action.as_str());
    let sent = owner_retry::call(&slot.extensions, named, &call.target)?;
    let folder = call.target.folder.clone()?;
    Some(Plan::of(host, vec![sent]).intending(Intent::FolderRetried { folder }))
}

pub(crate) fn opening(
    state: &State,
    (row, extension, action): (&RowId, &str, &str),
) -> Result<RowOpening, sidebar::Error> {
    let (target, host) = on_row(state, row).map_err(sidebar::Error::from)?;
    let Some(slot) = state.hosts.iter().find(|slot| slot.spec.id == host) else {
        return Ok(RowOpening::Call);
    };
    let entries = slot.extensions.entries();
    if let Some(mode) = RowOpening::new_thread_mode(&entries, (extension, action)) {
        return draft(&target, mode);
    }
    let ids = ids_of(state, &target).map_err(sidebar::Error::from)?;
    let activity = activity_of(state.intents.view(slot).threads.get(&target.id));
    let asked = (&ids, activity);
    if let Some(opening) = ModalOpening::declared(&entries, (extension, action), asked)? {
        return Ok(RowOpening::Modal(Box::new(opening.on(&slot.spec))));
    }
    let opens = shell_opens(&entries, (extension, action), ROW_SURFACE);
    Ok(opens.map_or_else(|| unopened(&entries, (extension, action)), RowOpening::from))
}

fn unopened(
    entries: &[EntryView],
    named: (&str, &str),
) -> RowOpening {
    if RowOpening::holds(entries, named) {
        return RowOpening::Held;
    }
    RowOpening::Call
}

fn draft(
    target: &Target,
    mode: &str,
) -> Result<RowOpening, sidebar::Error> {
    let mode = Mode::of(mode).ok_or_else(|| sidebar::Error::Refused {
        reason: format!("the new-thread mode {mode:?} is not known"),
    })?;
    Ok(RowOpening::NewThread(
        DraftThread {
            id: String::new(),
            space: target.project.clone(),
            folder: target.folder.clone(),
            parent: String::new(),
            mode,
        }
        .placed(),
    ))
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use sidebar::RowId;

    use super::*;
    use crate::test_support::state;

    fn with_detached_owner() -> State {
        let (mut state, _) = state();
        let folder = json!({"id": "old", "spaceId": "p", "owner": "git", "forThread": "hc",
            "detached": true});
        let folder = serde_json::from_value(folder).unwrap();
        state.hosts[0].store.folders.put("old", 1, folder);
        state
    }

    fn run_in(
        state: &State,
        row: &str,
    ) -> Result<Plan, PlanError> {
        run(
            state,
            &Command::RunRowAction {
                row: RowId::from(row),
                extension: "git".into(),
                action: "git.detach".into(),
            },
        )
    }

    fn run_on(row: &str) -> Result<Plan, PlanError> {
        run_in(&state().0, row)
    }

    fn detached_body(
        folder: Option<&str>,
        thread: Option<&str>,
    ) -> serde_json::Value {
        let mut body = json!({"id": "git.detach", "origin": "user", "spaceId": "p"});
        let named = [("folderId", folder), ("threadId", thread)];
        for (key, id) in named.into_iter().filter(|(_, id)| id.is_some()) {
            body[key] = json!(id);
        }
        body
    }

    type Targeted = (
        &'static str,
        &'static str,
        Option<&'static str>,
        Option<&'static str>,
    );

    const CASES: [Targeted; 5] = [
        ("a plain folder row", "f", Some("f"), None),
        ("a labelled owned folder row", "rdo", Some("r"), None),
        ("a thread-keyed owned row", "bo", Some("b"), Some("bo")),
        ("a thread of its own", "t", None, Some("t")),
        ("a thread whose folder is detached", "hc", None, Some("hc")),
    ];

    #[test]
    fn a_row_runs_the_owners_action_on_its_space_folder_and_thread() {
        let state = with_detached_owner();
        for (name, row, folder, thread) in CASES {
            let plan = run_in(&state, row).unwrap();
            let call = &plan.calls[0];
            assert_eq!(
                (plan.host.as_str(), call.method, call.path.as_str()),
                ("local", "POST", "/v1/ext/git/action"),
                "{name}"
            );
            let wanted = detached_body(folder, thread);
            assert_eq!(call.body, Some(wanted), "{name}");
        }
        let after = After::FollowUp(Followed::new("git", Some("p")));
        assert_eq!(run_on("f").unwrap().after, after);
        assert!(run_on("ghost").is_err());
    }

    fn git_run(
        row: &str,
        action: &str,
    ) -> Command {
        Command::RunRowAction {
            row: RowId::from(row),
            extension: "git".into(),
            action: action.into(),
        }
    }

    fn assert_posts(state: &State) {
        let cases = [
            ("rdo", "git.retry", "/v1/spaces/p/folders/r/retry"),
            ("bo", "git.retry", "/v1/spaces/p/folders/b/retry"),
            ("rdo", "git.plain", "/v1/ext/git/action"),
        ];
        for (row, action, path) in cases {
            let command = git_run(row, action);
            let call = run(state, &command).unwrap().calls.remove(0);
            let sent = (call.method, call.path.as_str());
            assert_eq!(sent, ("POST", path), "{row} {action}");
        }
    }

    #[tokio::test]
    async fn a_retry_action_posts_the_folder_retry_route_and_no_action() {
        let (state, _) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        assert_posts(&state);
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
            holds: true,
        }))
    }

    #[test]
    fn a_close_that_takes_no_row_away_runs_like_any_item_with_the_dialogs_values() {
        let values = json!({"name": "feat"});
        let command = Command::CloseModal(Box::new(ModalClose {
            row: RowId::from("t"),
            extension: "git".into(),
            action: "git.move-to-branch".into(),
            operation: "op-1".into(),
            values: Some(values.clone()),
            consent: None,
            resume_consent: None,
            holds: false,
        }));
        let state = with_detached_owner();
        let plan = run(&state, &command).unwrap();
        let mut body = detached_body(None, Some("t"));
        body["action"] = json!("git.move-to-branch");
        body["values"] = values;
        assert_eq!(plan.calls[0].body, Some(body));
        assert_eq!(plan.removal, None);
        assert!(matches!(plan.intent, Some(Intent::ActionRun(_))));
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
            assert_eq!(call.body, Some(closed_body(wanted, resumed)));
            assert_eq!(plan.removal, Some(RowId::from("f")));
        }
    }

    fn closed_body(
        consent: &str,
        resumed: &str,
    ) -> serde_json::Value {
        json!({
            "id": "git.discard-done", "origin": "user", "values": {"alsoBranch": true},
            "consent": consent, "resumeConsent": resumed,
            "spaceId": "p", "folderId": "f"
        })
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

    async fn opened(
        row: &str,
        action: &str,
        endpoint: Option<&str>,
    ) -> Result<RowOpening, sidebar::Error> {
        let (state, _) = crate::test_support::rigs::modal_rig::rig("enabled:running", endpoint)
            .await
            .unwrap();
        opening(&state, (&RowId::from(row), "git", action))
    }

    fn modal_of(opening: RowOpening) -> Option<Box<ModalOpening>> {
        match opening {
            RowOpening::Modal(modal) => Some(modal),
            _ => None,
        }
    }

    fn draft_of(opening: RowOpening) -> Option<DraftThread> {
        match opening {
            RowOpening::NewThread(draft) => Some(draft),
            _ => None,
        }
    }

    #[tokio::test]
    async fn a_declared_modal_item_opens_a_modal_with_the_ids_of_its_row() {
        let modal = opened("f", "git.discard", None).await.unwrap();
        let modal = modal_of(modal).unwrap();
        assert_eq!(modal.params, [("folder".to_owned(), "f".to_owned())]);
        assert_eq!(modal.on_close.as_deref(), Some("git.discard-done"));
        assert_eq!(modal.when.as_deref(), Some("work-at-risk"));
    }

    fn assert_modal_folders(state: &State) {
        let cases = [("f", "f"), ("bo", "b"), ("rdo", "r")];
        for (row, folder) in cases {
            let asked = (&RowId::from(row), "git", "git.discard");
            let modal = modal_of(opening(state, asked).unwrap()).unwrap();
            let wanted = [("folder".to_owned(), folder.to_owned())];
            assert_eq!(modal.params, wanted, "{row}");
        }
    }

    #[tokio::test]
    async fn a_thread_keyed_rows_modal_is_given_the_folder_of_the_row() {
        let (state, _) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        assert_modal_folders(&state);
    }

    #[tokio::test]
    async fn a_menu_item_that_opens_a_modal_never_sends_its_action_itself() {
        let opened_now = opened("f", "git.discard-now", None).await.unwrap();
        assert!(modal_of(opened_now).is_some());
        let refused = opened("f", "git.delete", None).await.unwrap_err();
        assert!(refused.to_string().contains("gone"), "{refused}");
    }

    #[tokio::test]
    async fn an_item_that_opens_nothing_or_sits_on_an_unknown_row_calls_the_extension() {
        assert_eq!(
            opened("f", "git.plain", None).await.unwrap(),
            RowOpening::Call
        );
        assert_eq!(
            opened("f", "git.nothing", None).await.unwrap(),
            RowOpening::Call
        );
        assert!(opened("ghost", "git.discard", None).await.is_err());
    }

    #[tokio::test]
    async fn an_item_that_opens_a_tab_or_a_panel_says_which_and_calls_nothing() {
        let found = [
            opened("f", "git.review", None).await.unwrap(),
            opened("f", "git.changes", None).await.unwrap(),
            opened("f", "git.space-review", None).await.unwrap(),
        ];
        let wanted = [
            RowOpening::IdeTab("review".into()),
            RowOpening::Sidebar("changes".into()),
            RowOpening::Call,
        ];
        assert_eq!(found, wanted);
    }

    #[tokio::test]
    async fn a_held_item_is_held_unless_it_opens_a_modal_a_thread_a_tab_or_a_panel() {
        let held = [
            opened("f", "git.prune", None).await.unwrap(),
            opened("f", "git.wipe", None).await.unwrap(),
        ];
        assert_eq!(held, [RowOpening::Held, RowOpening::Held]);
        let modal = opened("f", "git.ask", None).await.unwrap();
        assert!(modal_of(modal).is_some());
        let drafted = opened("f", "git.bring", None).await.unwrap();
        assert!(draft_of(drafted).is_some());
        let tab = opened("f", "git.review", None).await.unwrap();
        assert_eq!(tab, RowOpening::IdeTab("review".into()));
    }

    #[tokio::test]
    async fn a_new_thread_item_drafts_a_thread_in_the_rows_folder_with_its_mode() {
        let draft = opened("f", "git.import", None).await.unwrap();
        let draft = draft_of(draft).unwrap();
        let shape = (
            draft.space.as_str(),
            draft.folder.as_str(),
            draft.parent.as_str(),
        );
        assert_eq!(shape, ("p", "f", ""));
        assert_eq!(draft.mode, Mode::Import);
        assert!(DraftThread::is_draft(&draft.id));
    }

    #[tokio::test]
    async fn an_unknown_new_thread_mode_is_refused_with_its_reason_and_calls_nothing() {
        let (state, daemon) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        let seen = daemon.seen().len();
        let refused = opening(&state, (&RowId::from("f"), "git", "git.clone")).unwrap_err();
        assert!(refused.to_string().contains("clone"), "{refused}");
        assert_eq!(daemon.seen().len(), seen);
    }
}
