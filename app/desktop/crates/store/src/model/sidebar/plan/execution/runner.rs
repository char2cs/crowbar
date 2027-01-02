use daemonapi::Call;
use serde_json::Value;
use sidebar::RowId;

use crate::model::live::Hub;
use crate::model::live::PlanError;
use crate::model::live::Provider;
use crate::model::live::State;
use crate::model::live::Surface;
use crate::model::live::fleet::catalog as providers;
use crate::model::live::{Outcome, OutcomeSink};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::runner::begun::Begun;

mod approval;
mod begun;
mod hold;
mod host_unanswered;
mod lost_answer;

pub(crate) fn begin(
    hub: &Hub,
    plan: Plan,
) -> Begun {
    let ticket = hold::holds(&plan)
        .then(|| hub.edit(|state| hold::hold(state, &plan)))
        .flatten();
    let recovery = hub.read(|state| lost_answer::last_recovery(state, &plan.host));
    Begun {
        plan,
        ticket,
        recovery,
    }
}

pub(crate) async fn run(
    hub: &Hub,
    plan: Plan,
    outcome: &OutcomeSink,
) {
    end(hub, begin(hub, plan), outcome).await;
}

pub(crate) async fn end(
    hub: &Hub,
    begun: Begun,
    outcome: &OutcomeSink,
) {
    let Begun { plan, ticket, .. } = &begun;
    if let Some(id) = plan.dropping.as_deref() {
        hub.edit(|state| state.drop_local(id));
    }
    if plan.calls.is_empty() && plan.dropping.is_some() {
        return;
    }
    if let Some(row) = plan.pending.clone() {
        hub.edit(|state| state.add_local(row));
    }
    let answer = carry_out(hub, plan).await;
    if matches!(&answer, Err(error) if error.is_unanswered()) {
        return lost_answer::leave_to_the_list(hub, &begun, outcome).await;
    }
    let shown_in_place = ticket.is_some_and(|ticket| {
        hub.edit(|state| hold::answered(state, (&plan.host, ticket), &answer))
    });
    match (answer, &plan.removal) {
        (Ok(answer), _) => {
            finish(hub, (plan, &answer), outcome);
            hold::announce(plan, outcome);
        },
        (Err(PlanError::HostUnanswered(notice)), _) => {
            host_unanswered::tell(hub, plan, outcome, notice);
        },
        (Err(error), Some(row)) => keep(row, &error, outcome),
        (Err(error), None) if shown_in_place => approval::asked(&error)
            .into_iter()
            .for_each(|asked| outcome(asked)),
        (Err(error), None) => fail(hub, plan, outcome, &error),
    }
    if hold::holds(plan) {
        hub.edit(|state| hold::release(state, plan));
    }
}

async fn carry_out(
    hub: &Hub,
    plan: &Plan,
) -> Result<Value, PlanError> {
    let client = hub
        .read(|state| client_of(state, &plan.host))
        .ok_or_else(|| PlanError::UnknownHost(plan.host.clone()))?;
    let provider = chosen_provider(hub, &client, plan).await?;
    let mut answer = Value::Null;
    for call in plan.calls.iter().cloned() {
        answer = send(&client, call, provider.as_ref().zip(Some(plan.landing))).await?;
    }
    Ok(answer)
}

async fn chosen_provider(
    hub: &Hub,
    client: &daemonapi::Client,
    plan: &Plan,
) -> Result<Option<Provider>, PlanError> {
    if !plan.needs_provider {
        return Ok(None);
    }
    pick_provider(client, hub, &plan.host).await.map(Some)
}

async fn send(
    client: &daemonapi::Client,
    mut call: Call,
    chosen: Option<(&Provider, Surface)>,
) -> Result<Value, PlanError> {
    if let Some((body, (provider, landing))) = call.body.as_mut().zip(chosen) {
        providers::fill(body, &provider.id);
        providers::land(body, (provider, landing));
    }
    client
        .send(call)
        .await
        .map_err(|error| PlanError::Daemon(error.into()))
}

fn client_of(
    state: &State,
    host: &str,
) -> Option<daemonapi::Client> {
    state
        .hosts
        .iter()
        .find(|slot| slot.spec.id == host)
        .map(|slot| slot.client.clone())
}

async fn pick_provider(
    client: &daemonapi::Client,
    hub: &Hub,
    host: &str,
) -> Result<Provider, PlanError> {
    let all = providers::list(client)
        .await
        .map_err(|error| hub.read(|state| host_unanswered::unanswered(state, host, error)))?;
    let terminal = all.iter().any(Provider::offers_terminal);
    hub.edit(|state| state.set_terminal_threads(host, Some(terminal).into()));
    providers::pick(&all)
        .cloned()
        .ok_or(PlanError::NoAgentEnabled)
}

fn finish(
    hub: &Hub,
    (plan, answer): (&Plan, &Value),
    outcome: &OutcomeSink,
) {
    match plan.after.clone() {
        After::Nothing => {},
        After::OpenChat { chat, project } => outcome(Outcome::OpenChat { chat, project }),
        After::OpenDraft(draft) => outcome(Outcome::OpenDraft(draft)),
        After::ComposeChat(draft) => outcome(Outcome::ComposeChat(draft)),
        After::Reveal(row) => outcome(Outcome::RevealFolder(row)),
        After::MoveFile(moved) => outcome(Outcome::FileMoved(moved)),
        After::SelectProject(id) => hub.edit(|state| state.spaces.choose(&plan.host, &id)),
        After::NameFolder { id, name } => outcome(Outcome::NameRow {
            row: RowId::from(id.as_str()),
            name,
        }),
        After::AnnounceTaken(taken) => taken
            .announce(answer)
            .into_iter()
            .for_each(|named| outcome(named)),
        After::FollowUp(followed) => hub
            .read(|state| followed.outcome(state, answer))
            .into_iter()
            .for_each(|opened| outcome(opened)),
        After::Open { followed, opens } => outcome(followed.opening(opens)),
    }
}

fn keep(
    row: &RowId,
    error: &PlanError,
    outcome: &OutcomeSink,
) {
    let Some(asked) = approval::asked(error) else {
        return outcome(refused_removal(row, error));
    };
    outcome(Outcome::RowKept(row.clone()));
    outcome(asked);
}

fn refused_removal(
    row: &RowId,
    error: &PlanError,
) -> Outcome {
    Outcome::RemovalRefused {
        row: row.clone(),
        reason: error.to_string(),
    }
}

fn fail(
    hub: &Hub,
    plan: &Plan,
    outcome: &OutcomeSink,
    error: &PlanError,
) {
    let reason = error.to_string();
    if let Some(row) = &plan.pending {
        hub.edit(|state| state.fail_local(&row.id, &reason));
    }
    if let Some(asked) = approval::asked(error) {
        return outcome(asked);
    }
    let Some(title) = plan.failure.clone() else {
        return outcome(Outcome::Failed(reason));
    };
    if let Some(lead) = &plan.alerting {
        let message = format!("{lead}: {reason}");
        return outcome(Outcome::Alert { title, message });
    }
    outcome(Outcome::Refused { title, reason });
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use std::sync::{Arc, Mutex};

    use serde_json::json;

    use super::*;
    use daemonapi::Call;

    use crate::model::live::{DraftThread, PendingRow};
    use crate::model::sidebar::plan::execution::outcome::after::After;
    use crate::model::sidebar::plan::execution::planner::plan;
    use crate::test_support::{FakeFiles, state};

    type Heard = Arc<Mutex<Vec<Outcome>>>;

    fn sink() -> (OutcomeSink, Heard) {
        let seen = Arc::new(Mutex::new(Vec::new()));
        let keep = Arc::clone(&seen);
        let sink: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        (sink, seen)
    }

    fn pending(id: &str) -> PendingRow {
        PendingRow {
            id: id.into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: None,
            operation: None,
        }
    }

    async fn a_create_picks_an_agent_sends_its_call_and_opens_the_chat() {
        let (state, daemon) = state();
        daemon.ok("GET", "/v1/providers", r#"[{"id":"codex","enabled":false},{"id":"claude","enabled":true,"connected":true,"hasTerminal":true}]"#);
        daemon.ok("POST", "/v1/spaces/p/threads", r#"{"id":"n"}"#);
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of(
            "local",
            vec![Call::post("/v1/spaces/p/threads").json(json!({"id": "n", "provider": null}))],
        )
        .showing(pending("n"))
        .then(After::open_chat("n", "p"))
        .with_provider();
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let posted = daemon
            .seen()
            .into_iter()
            .find(|call| call.method == "POST")
            .unwrap();
        assert_eq!(posted.body.unwrap()["provider"], "claude");
        let (chat, project) = ("n".into(), "p".into());
        assert_eq!(*seen.lock().unwrap(), [Outcome::OpenChat { chat, project }]);
        assert!(hub.read(|state| state.hosts[0].terminal_threads));
        assert_eq!(hub.read(|state| state.local_rows.len()), 1);
    }

    async fn surface_posted(able: &str) -> Option<String> {
        let (state, daemon) = state();
        let listed = format!(
            r#"[{{"id":"claude","enabled":true,"connected":true,"hasTerminal":true,"terminalStartHere":{able}}}]"#
        );
        daemon.ok("GET", "/v1/providers", &listed);
        daemon.ok("POST", "/v1/spaces/p/threads", r#"{"id":"n"}"#);
        let hub = Hub::new(state, Arc::new(|| {}));
        let body = json!({"id": "n", "provider": null});
        let call = Call::post("/v1/spaces/p/threads").json(body);
        let plan = Plan::of("local", vec![call])
            .with_provider()
            .landing_on(Surface::Terminal);
        run(&hub, plan, &sink().0).await;
        let posted = daemon
            .seen()
            .into_iter()
            .find(|call| call.method == "POST")?;
        posted.body?["surface"].as_str().map(str::to_owned)
    }

    async fn a_terminal_landing_reaches_the_create_only_when_the_chosen_agent_can_start_there() {
        assert_eq!(surface_posted("true").await.as_deref(), Some("terminal"));
        assert_eq!(surface_posted("false").await, None);
    }

    async fn a_refusal_stays_on_the_pending_row_and_reaches_the_shell() {
        let (state, daemon) = state();
        daemon.answer(
            ("POST", "/v1/spaces/p/threads"),
            409,
            r#"{"success":false,"error":"workspace is busy"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan =
            Plan::of("local", vec![Call::post("/v1/spaces/p/threads")]).showing(pending("n"));
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        assert_eq!(
            hub.read(|state| state.local_rows[0].failure.clone())
                .as_deref(),
            Some("workspace is busy")
        );
        assert_eq!(
            *seen.lock().unwrap(),
            [Outcome::Failed("workspace is busy".into())]
        );
    }

    async fn a_titled_command_fails_under_its_title_over_the_daemons_reason() {
        let (state, daemon) = state();
        daemon.answer(
            ("POST", "/v1/spaces/p/threads"),
            409,
            r#"{"success":false,"error":"workspace is busy"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of("local", vec![Call::post("/v1/spaces/p/threads")])
            .failing_as(Some("New thread failed".into()));
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let refused = Outcome::Refused {
            title: "New thread failed".into(),
            reason: "workspace is busy".into(),
        };
        assert_eq!(*seen.lock().unwrap(), [refused]);
    }

    async fn no_enabled_agent_stops_before_any_create_and_a_drop_plan_only_forgets() {
        let (state, daemon) = state();
        daemon.ok("GET", "/v1/providers", "[]");
        let hub = Hub::new(state, Arc::new(|| {}));
        let (outcome, seen) = sink();
        let plan = Plan::of("local", vec![Call::post("/v1/spaces/p/threads")]).with_provider();
        run(&hub, plan, &outcome).await;
        assert!(daemon.seen().iter().all(|call| call.method == "GET"));
        assert!(matches!(seen.lock().unwrap()[0], Outcome::Failed(_)));
        hub.edit(|state| state.add_local(pending("x")));
        let mut forget = Plan::of("", Vec::new());
        forget.dropping = Some("x".into());
        run(&hub, forget, &outcome).await;
        assert!(hub.read(|state| state.local_rows.is_empty()));
    }

    async fn a_plan_that_drops_a_row_and_has_a_call_does_both() {
        let (mut state, daemon) = state();
        state.add_local(pending("x"));
        daemon.ok("DELETE", "/v1/operations/op", "{}");
        let hub = Hub::new(state, Arc::new(|| {}));
        let mut plan = Plan::of("local", vec![Call::delete("/v1/operations/op")]);
        plan.dropping = Some("x".into());
        run(&hub, plan, &sink().0).await;
        assert!(hub.read(|state| state.local_rows.is_empty()));
        assert_eq!(daemon.seen().len(), 1);
    }

    async fn selecting_a_created_space_makes_it_active() {
        let (state, daemon) = state();
        daemon.ok("POST", "/v1/spaces", "{}");
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of("local", vec![Call::post("/v1/spaces")])
            .then(After::SelectProject("q".into()));
        run(&hub, plan, &sink().0).await;
        assert_eq!(
            hub.read(|state| state.spaces.on("local").map(str::to_owned))
                .as_deref(),
            Some("q")
        );
    }

    async fn an_icon_target_is_busy_while_its_request_runs_and_free_when_it_ends_either_way() {
        let (state, daemon) = state();
        daemon.ok("PUT", "/v1/spaces/p/icon/emoji", "{}");
        let hub_of = Arc::new(std::sync::OnceLock::<std::sync::Weak<Hub>>::new());
        let marks = Arc::new(Mutex::new(Vec::new()));
        let (reader, heard) = (Arc::clone(&hub_of), Arc::clone(&marks));
        let target = sidebar::IconTarget::Space(sidebar::ProjectId::from("p"));
        let watched = target.clone();
        let signal: crate::model::live::ChangeSignal = Arc::new(move || {
            let hub = reader.get().and_then(std::sync::Weak::upgrade);
            let busy = hub.map(|hub| hub.read(|state| state.marking.contains(&watched)));
            heard.lock().unwrap().extend(busy);
        });
        let hub = Hub::new(state, signal);
        hub_of.set(Arc::downgrade(&hub)).unwrap();
        for path in ["emoji", "refused"] {
            let call = Call::put(format!("/v1/spaces/p/icon/{path}"));
            let plan = Plan::of("local", vec![call]).marking(target.clone());
            run(&hub, plan, &sink().0).await;
        }
        assert_eq!(*marks.lock().unwrap(), [true, false, true, false]);
    }

    async fn a_created_folder_opens_its_name_for_editing() {
        let (state, daemon) = state();
        daemon.ok("POST", "/v1/spaces/p/folders", r#"{"id":"nf"}"#);
        let hub = Hub::new(state, Arc::new(|| {}));
        let call = Call::post("/v1/spaces/p/folders");
        let naming = After::NameFolder {
            id: "nf".into(),
            name: "New folder".into(),
        };
        let plan = Plan::of("local", vec![call]).then(naming);
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let named = Outcome::NameRow {
            row: RowId::from("nf"),
            name: "New folder".into(),
        };
        assert_eq!(*seen.lock().unwrap(), [named]);
    }

    async fn compose_thread_creates_a_home_thread_on_its_terminal_and_answers_compose_chat() {
        let (state, daemon) = state();
        let able = r#"[{"id":"claude","enabled":true,"connected":true,"hasTerminal":true,"terminalStartHere":true}]"#;
        daemon.ok("GET", "/v1/providers", able);
        daemon.ok("POST", "/v1/spaces/p/threads", "{}");
        let compose = sidebar::Command::ComposeThread("p".into());
        let plan = plan((&state, &FakeFiles::default()), Follower::MAIN, &compose).unwrap();
        let (outcome, seen) = sink();
        run(&Hub::new(state, Arc::new(|| {})), plan, &outcome).await;
        let calls = daemon.seen();
        let posted = calls.iter().find(|call| call.method == "POST").unwrap();
        let body = posted.body.as_ref().unwrap();
        let sent = ["surface", "folder", "parentThreadId"].map(|key| &body[key]);
        assert_eq!(sent, ["terminal", "", ""]);
        let created = DraftThread {
            id: body["id"].as_str().unwrap().to_owned(),
            space: "p".into(),
            folder: String::new(),
            parent: String::new(),
            mode: crate::footer::Mode::New,
        };
        assert_eq!(*seen.lock().unwrap(), [Outcome::ComposeChat(created)]);
    }

    async fn a_click_answer_carrying_a_follow_up_hands_it_to_the_shell_once() {
        let (state, daemon) = state();
        let then = r#"{"value":"{}","then":{"kind":"show-panel","panel":"changes"}}"#;
        daemon.ok("POST", "/v1/ext/git/action", then);
        let hub = Hub::new(state, Arc::new(|| {}));
        let call = Call::post("/v1/ext/git/action");
        let followed = crate::model::sidebar::plan::execution::outcome::follow_up::Followed::new(
            "git",
            Some("p"),
        );
        let plan = Plan::of("local", vec![call]).then(After::FollowUp(followed));
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        assert_eq!(*seen.lock().unwrap(), [Outcome::ShowPanel(panel)]);
    }

    const UNAPPROVED: &str = r#"{"success":false,"error":"git may not do that yet","code":"needs_approval","data":{"extension":"git"}}"#;

    async fn refused_as(
        plan: Plan,
        body: &str,
    ) -> Vec<Outcome> {
        let (state, daemon) = state();
        daemon.answer(("POST", "/v1/ext/git/action"), 403, body);
        let (outcome, seen) = sink();
        run(&Hub::new(state, Arc::new(|| {})), plan, &outcome).await;
        let seen = seen.lock().unwrap();
        seen.clone()
    }

    fn action_plan() -> Plan {
        let call = Call::post("/v1/ext/git/action");
        Plan::of("local", vec![call]).failing_as(Some("Failed to run git.sync".into()))
    }

    fn needs_approval() -> Outcome {
        Outcome::NeedsApproval {
            extension: "git".into(),
            message: "git may not do that yet".into(),
        }
    }

    async fn a_refusal_for_want_of_approval_is_told_as_that_after_a_held_row_is_back() {
        let told = refused_as(action_plan(), UNAPPROVED).await;
        assert_eq!(told, [needs_approval()]);
        let held = action_plan().removing(RowId::from("f"));
        let told = refused_as(held, UNAPPROVED).await;
        assert_eq!(told, [Outcome::RowKept(RowId::from("f")), needs_approval()]);
        let other = r#"{"success":false,"error":"not now","code":"forbidden"}"#;
        let refused = Outcome::Refused {
            title: "Failed to run git.sync".into(),
            reason: "not now".into(),
        };
        assert_eq!(refused_as(action_plan(), other).await, [refused]);
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 12] = [
        || Box::pin(a_refusal_for_want_of_approval_is_told_as_that_after_a_held_row_is_back()),
        || Box::pin(a_plan_that_drops_a_row_and_has_a_call_does_both()),
        || {
            Box::pin(
                compose_thread_creates_a_home_thread_on_its_terminal_and_answers_compose_chat(),
            )
        },
        || Box::pin(a_create_picks_an_agent_sends_its_call_and_opens_the_chat()),
        || {
            Box::pin(
                a_terminal_landing_reaches_the_create_only_when_the_chosen_agent_can_start_there(),
            )
        },
        || Box::pin(a_refusal_stays_on_the_pending_row_and_reaches_the_shell()),
        || Box::pin(a_titled_command_fails_under_its_title_over_the_daemons_reason()),
        || Box::pin(no_enabled_agent_stops_before_any_create_and_a_drop_plan_only_forgets()),
        || Box::pin(selecting_a_created_space_makes_it_active()),
        || Box::pin(a_created_folder_opens_its_name_for_editing()),
        || Box::pin(a_click_answer_carrying_a_follow_up_hands_it_to_the_shell_once()),
        || {
            Box::pin(
                an_icon_target_is_busy_while_its_request_runs_and_free_when_it_ends_either_way(),
            )
        },
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn every_run_ends_as_its_command_says() {
        run_all().await;
    }
}
