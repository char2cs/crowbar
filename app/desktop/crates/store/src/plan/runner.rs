use daemonapi::Call;
use serde_json::Value;

use crate::live::Hub;
use crate::live::OutcomeSink;
use crate::live::PlanError;
use crate::live::Provider;
use crate::live::State;
use crate::live::Surface;
use crate::live::fleet::catalog as providers;
use crate::plan::Plan;
use crate::plan::runner::finishing::{fail, finish};

mod finishing;
mod hold;
mod host_unanswered;
mod settle;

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

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};

    use serde_json::json;

    use super::*;
    use daemonapi::Call;

    use crate::live::{DraftThread, Outcome, PendingRow};
    use crate::plan::after::After;
    use crate::plan::planner::plan;
    use crate::test_support::{FakeFiles, state};

    pub(super) type Heard = Arc<Mutex<Vec<Outcome>>>;

    pub(super) fn sink() -> (OutcomeSink, Heard) {
        let seen = Arc::new(Mutex::new(Vec::new()));
        let keep = Arc::clone(&seen);
        let sink: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        (sink, seen)
    }

    pub(super) fn pending(id: &str) -> PendingRow {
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

    fn committing(
        hub: &Hub,
        follower: crate::live::Follower,
    ) -> bool {
        let following = hub.read(|state| state.panels.following(follower).cloned());
        following.is_some_and(|following| following.committing)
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
        let window = hub.edit(|state| state.panels.add());
        for path in ["commit", "refused"] {
            let call = Call::post(format!("/v0/chats/hc/git/{path}"));
            let plan = Plan::of("local", vec![call]).committing(window);
            run(&hub, plan, &sink().0).await;
            assert!(!committing(&hub, window), "{path}");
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

    async fn compose_thread_creates_a_home_thread_on_its_terminal_and_answers_compose_chat() {
        let (state, daemon) = state();
        let able = r#"[{"id":"claude","enabled":true,"connected":true,"hasTerminal":true,"terminalStartHere":true}]"#;
        daemon.ok("GET", "/v0/settings/chat/providers", able);
        daemon.ok("POST", "/v0/projects/p/home/chats", "{}");
        let compose = sidebar::Command::ComposeThread("p".into());
        let plan = plan(
            (&state, &FakeFiles::default()),
            crate::live::Follower::MAIN,
            &compose,
        )
        .unwrap();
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

    const CASES: [Case; 6] = [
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
        || Box::pin(no_enabled_agent_stops_before_any_create_and_a_drop_plan_only_forgets()),
        || Box::pin(a_commit_is_marked_while_it_runs_and_unmarked_when_it_ends_either_way()),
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
