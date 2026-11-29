use daemonapi::Call;
use serde::Deserialize;
use serde_json::Value;
use sidebar::RowId;

use crate::live::HostSlot;
use crate::live::Hub;
use crate::live::PlacementAnswer;
use crate::live::PlanError;
use crate::live::Provider;
use crate::live::State;
use crate::live::Surface;
use crate::live::{Outcome, OutcomeSink};
use crate::live::{fleet::catalog as providers, panel_loader::changes_reload};
use crate::plan::Plan;
use crate::plan::after::After;

mod hold;
mod host_unanswered;
mod settle;

const FOLDER: &str = "folder";
const ID: &str = "id";
const TITLE: &str = "title";

pub(crate) async fn run(
    hub: &Hub,
    plan: Plan,
    outcome: &OutcomeSink,
) {
    if let Some(id) = plan.dropping.as_deref() {
        hub.edit(|state| state.drop_local(id));
        return;
    }
    if let Some(row) = plan.pending.clone() {
        hub.edit(|state| state.add_local(row));
    }
    let holding = hold::holds(&plan);
    if holding {
        hub.edit(|state| hold::hold(state, &plan));
    }
    match (carry_out(hub, &plan).await, &plan.removal) {
        (Ok(answer), _) => {
            finish(hub, (&plan, &answer), outcome).await;
            hold::announce(&plan, outcome);
        },
        (Err(PlanError::HostUnanswered(notice)), _) => {
            host_unanswered::tell(hub, &plan, outcome, notice);
        },
        (Err(error), Some(removal)) => outcome(removal.refused(&error)),
        (Err(reason), None) => fail(hub, &plan, outcome, reason.to_string()),
    }
    if holding {
        hub.edit(|state| hold::release(state, &plan));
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
        let awaited = plan
            .settling
            .clone()
            .filter(|operation| settle::starts(&call, operation));
        answer = send(&client, call, provider.as_ref().zip(Some(plan.landing))).await?;
        settle::settled(hub, (&plan.host, awaited)).await?;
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

fn named_folder(answer: &Value) -> Option<Outcome> {
    let folder = answer.get(FOLDER)?;
    let id = folder.get(ID)?.as_str()?;
    let name = folder.get(TITLE)?.as_str()?;
    Some(Outcome::NameRow {
        row: RowId::from(id),
        name: name.to_owned(),
    })
}

async fn finish(
    hub: &Hub,
    (plan, answer): (&Plan, &Value),
    outcome: &OutcomeSink,
) {
    match plan.after.clone() {
        After::Nothing => {},
        After::OpenChat { chat, project } => outcome(Outcome::OpenChat { chat, project }),
        After::OpenDraft(draft) => outcome(Outcome::OpenDraft(draft)),
        After::ComposeChat(draft) => outcome(Outcome::ComposeChat(draft)),
        After::SelectProject(id) => hub.edit(|state| state.spaces.choose(&plan.host, &id)),
        After::ReloadChanges => changes_reload::reload(hub).await,
        After::NameFolder => named_folder(answer)
            .into_iter()
            .for_each(|named| outcome(named)),
        After::SettleName(row) => outcome(Outcome::NameAnswered { row, refusal: None }),
        After::Place(workspace) => place(hub, (&plan.host, &workspace), answer),
        After::AnnounceTaken(taken) => taken
            .announce(answer)
            .into_iter()
            .for_each(|named| outcome(named)),
    }
}

fn place(
    hub: &Hub,
    (host, workspace): (&str, &str),
    answer: &Value,
) {
    let Ok(placed) = PlacementAnswer::deserialize(answer) else {
        return tracing::warn!("a workspace placement answered an unreadable body");
    };
    let file = |slot: &mut HostSlot| placed.apply((workspace, &mut slot.store));
    hub.edit(|state| state.host_mut(host).map(file));
}

fn fail(
    hub: &Hub,
    plan: &Plan,
    outcome: &OutcomeSink,
    reason: String,
) {
    if let Some(row) = &plan.pending {
        hub.edit(|state| state.fail_local(&row.id, &reason));
    }
    if let After::SettleName(row) = &plan.after {
        let row = row.clone();
        let refusal = Some(reason);
        return outcome(Outcome::NameAnswered { row, refusal });
    }
    let Some(title) = plan.failure.clone() else {
        return outcome(Outcome::Failed(reason));
    };
    let reason = plan.explained.clone().unwrap_or(reason);
    if let Some(lead) = &plan.alerting {
        let message = format!("{lead}: {reason}");
        return outcome(Outcome::Alert { title, message });
    }
    outcome(Outcome::Refused { title, reason });
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};

    use serde_json::json;

    use super::*;
    use daemonapi::Call;

    use crate::live::{DraftThread, PendingRow};
    use crate::plan::after::After;
    use crate::plan::planner::plan;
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
            scope: String::new(),
            parent: String::new(),
            failure: None,
            operation: None,
        }
    }

    async fn a_create_picks_an_agent_sends_its_call_and_opens_the_chat() {
        let (state, daemon) = state();
        daemon.ok("GET", "/v0/settings/chat/providers", r#"[{"id":"codex","enabled":false},{"id":"claude","enabled":true,"connected":true,"hasTerminal":true}]"#);
        daemon.ok("POST", "/v0/projects/p/home/chats", r#"{"id":"n"}"#);
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of(
            "local",
            vec![
                Call::post("/v0/projects/p/home/chats").json(json!({"id": "n", "provider": null})),
            ],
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
        daemon.ok("GET", "/v0/settings/chat/providers", &listed);
        daemon.ok("POST", "/v0/projects/p/home/chats", r#"{"id":"n"}"#);
        let hub = Hub::new(state, Arc::new(|| {}));
        let body = json!({"id": "n", "provider": null});
        let call = Call::post("/v0/projects/p/home/chats").json(body);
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
            ("POST", "/v0/projects/p/home/chats"),
            409,
            r#"{"success":false,"error":"workspace is busy"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan =
            Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")]).showing(pending("n"));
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
            ("POST", "/v0/projects/p/home/chats"),
            409,
            r#"{"success":false,"error":"workspace is busy"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")])
            .failing_as(Some("New thread failed".into()));
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let refused = Outcome::Refused {
            title: "New thread failed".into(),
            reason: "workspace is busy".into(),
        };
        assert_eq!(*seen.lock().unwrap(), [refused]);
        let explained = Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")])
            .failing_as(Some("New thread failed".into()))
            .explaining("Try again.");
        run(&hub, explained, &outcome).await;
        let told = Outcome::Refused {
            title: "New thread failed".into(),
            reason: "Try again.".into(),
        };
        assert_eq!(
            seen.lock().unwrap()[1],
            told,
            "a set reason replaces the daemon's"
        );
    }

    async fn no_enabled_agent_stops_before_any_create_and_a_drop_plan_only_forgets() {
        let (state, daemon) = state();
        daemon.ok("GET", "/v0/settings/chat/providers", "[]");
        let hub = Hub::new(state, Arc::new(|| {}));
        let (outcome, seen) = sink();
        let plan = Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")]).with_provider();
        run(&hub, plan, &outcome).await;
        assert!(daemon.seen().iter().all(|call| call.method == "GET"));
        assert!(matches!(seen.lock().unwrap()[0], Outcome::Failed(_)));
        hub.edit(|state| state.add_local(pending("x")));
        let mut forget = Plan::of("", Vec::new());
        forget.dropping = Some("x".into());
        run(&hub, forget, &outcome).await;
        assert!(hub.read(|state| state.local_rows.is_empty()));
    }

    async fn selecting_a_created_space_makes_it_active() {
        let (state, daemon) = state();
        daemon.ok("POST", "/v0/projects", "{}");
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of("local", vec![Call::post("/v0/projects")])
            .then(After::SelectProject("q".into()));
        run(&hub, plan, &sink().0).await;
        assert_eq!(
            hub.read(|state| state.spaces.on("local").map(str::to_owned))
                .as_deref(),
            Some("q")
        );
    }

    async fn a_commit_is_marked_while_it_runs_and_unmarked_when_it_ends_either_way() {
        let (state, daemon) = state();
        daemon.ok("POST", "/v0/chats/hc/git/commit", "{}");
        daemon.answer(
            ("POST", "/v0/chats/hc/git/refused"),
            409,
            r#"{"success":false,"error":"nothing to commit"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        for path in ["commit", "refused"] {
            let call = Call::post(format!("/v0/chats/hc/git/{path}"));
            run(&hub, Plan::of("local", vec![call]).committing(), &sink().0).await;
            assert!(!hub.read(|state| state.panels.committing), "{path}");
        }
    }

    async fn an_icon_target_is_busy_while_its_request_runs_and_free_when_it_ends_either_way() {
        let (state, daemon) = state();
        daemon.ok("PUT", "/v0/projects/p/icon/emoji", "{}");
        let hub_of = Arc::new(std::sync::OnceLock::<std::sync::Weak<Hub>>::new());
        let marks = Arc::new(Mutex::new(Vec::new()));
        let (reader, heard) = (Arc::clone(&hub_of), Arc::clone(&marks));
        let target = sidebar::IconTarget::Space(sidebar::ProjectId::from("p"));
        let watched = target.clone();
        let signal: crate::live::ChangeSignal = Arc::new(move || {
            let hub = reader.get().and_then(std::sync::Weak::upgrade);
            let busy = hub.map(|hub| hub.read(|state| state.marking.contains(&watched)));
            heard.lock().unwrap().extend(busy);
        });
        let hub = Hub::new(state, signal);
        hub_of.set(Arc::downgrade(&hub)).unwrap();
        for path in ["emoji", "refused"] {
            let call = Call::put(format!("/v0/projects/p/icon/{path}"));
            let plan = Plan::of("local", vec![call]).marking(target.clone());
            run(&hub, plan, &sink().0).await;
        }
        assert_eq!(*marks.lock().unwrap(), [true, false, true, false]);
    }

    async fn a_created_folder_opens_its_name_for_editing() {
        let (state, daemon) = state();
        let made = r#"{"folder":{"id":"nf","title":"New folder"},"shifted":[]}"#;
        daemon.ok("POST", "/v0/projects/p/home/chats/folders", made);
        let hub = Hub::new(state, Arc::new(|| {}));
        let call = Call::post("/v0/projects/p/home/chats/folders");
        let plan = Plan::of("local", vec![call]).then(After::NameFolder);
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let named = Outcome::NameRow {
            row: RowId::from("nf"),
            name: "New folder".into(),
        };
        assert_eq!(*seen.lock().unwrap(), [named]);
    }

    const NOT_A_BRANCH: &str =
        r#"{"success":false,"error":"\"bad..name\" is not a valid branch name"}"#;

    async fn a_branch_name_closes_its_input_when_taken_and_keeps_it_over_a_refusal() {
        let (state, daemon) = state();
        let plan = crate::plan::create::make_branch(&state, ("t", "bad..name")).unwrap();
        let path = plan.calls[0].path.clone();
        daemon.answer(("POST", &path), 400, NOT_A_BRANCH);
        let hub = Hub::new(state, Arc::new(|| {}));
        let (outcome, seen) = sink();
        run(&hub, plan.clone(), &outcome).await;
        daemon.ok("POST", &path, "{}");
        run(&hub, plan, &outcome).await;
        let refused = Outcome::NameAnswered {
            row: RowId::from("t"),
            refusal: Some(r#""bad..name" is not a valid branch name"#.into()),
        };
        let taken = Outcome::NameAnswered {
            row: RowId::from("t"),
            refusal: None,
        };
        assert_eq!(*seen.lock().unwrap(), [refused, taken]);
    }

    async fn compose_thread_creates_a_home_thread_on_its_terminal_and_answers_compose_chat() {
        let (state, daemon) = state();
        let able = r#"[{"id":"claude","enabled":true,"connected":true,"hasTerminal":true,"terminalStartHere":true}]"#;
        daemon.ok("GET", "/v0/settings/chat/providers", able);
        daemon.ok("POST", "/v0/projects/p/home/chats", "{}");
        let compose = sidebar::Command::ComposeThread("p".into());
        let plan = plan((&state, &FakeFiles::default()), &compose).unwrap();
        let (outcome, seen) = sink();
        run(&Hub::new(state, Arc::new(|| {})), plan, &outcome).await;
        let calls = daemon.seen();
        let posted = calls.iter().find(|call| call.method == "POST").unwrap();
        let body = posted.body.as_ref().unwrap();
        let sent = ["surface", "workspaceId", "parentId"].map(|key| &body[key]);
        assert_eq!(sent, ["terminal", "hw", ""]);
        let created = DraftThread {
            id: body["id"].as_str().unwrap().to_owned(),
            project: "p".into(),
            repo: String::new(),
            workspace: "hw".into(),
            parent: String::new(),
        };
        assert_eq!(*seen.lock().unwrap(), [Outcome::ComposeChat(created)]);
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 11] = [
        || {
            Box::pin(
                compose_thread_creates_a_home_thread_on_its_terminal_and_answers_compose_chat(),
            )
        },
        || Box::pin(a_branch_name_closes_its_input_when_taken_and_keeps_it_over_a_refusal()),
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
        || Box::pin(a_commit_is_marked_while_it_runs_and_unmarked_when_it_ends_either_way()),
        || Box::pin(a_created_folder_opens_its_name_for_editing()),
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
