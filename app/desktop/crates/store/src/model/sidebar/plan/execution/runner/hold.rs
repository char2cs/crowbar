use serde_json::Value;

use crate::model::live::{Hub, Outcome, OutcomeSink, PlanError, State};
use crate::model::sidebar::plan::Plan;

pub(super) fn holds(plan: &Plan) -> bool {
    plan.marking.is_some() || plan.adding.is_some() || plan.intent.is_some()
}

pub(super) fn hold(
    state: &mut State,
    plan: &Plan,
) -> Option<u64> {
    state.marking.extend(plan.marking.clone());
    state.adding.extend(plan.adding.clone());
    let slot = state.hosts.iter().find(|slot| slot.spec.id == plan.host)?;
    let intended = (plan.host.as_str(), plan.intent.clone()?);
    Some(state.intents.hold(intended, &slot.store))
}

pub(super) fn show_locally(
    hub: &Hub,
    plan: &Plan,
) {
    if let Some(id) = plan.dropping.as_deref() {
        hub.edit(|state| state.drop_local(id));
    }
    if let Some(row) = plan.pending.clone() {
        hub.edit(|state| state.add_local(row));
    }
}

pub(super) fn answered(
    state: &mut State,
    (host, ticket): (&str, u64),
    answer: &Result<Value, PlanError>,
) -> bool {
    let stays = match answer {
        Ok(_) => {
            state.intents.answer(ticket);
            false
        },
        Err(refusal) => state.intents.refuse(ticket, Some(&refusal.to_string())),
    };
    if let Some(slot) = state.hosts.iter().find(|slot| slot.spec.id == host) {
        state.intents.settle((host, &slot.store));
    }
    stays
}

pub(super) fn release(
    state: &mut State,
    plan: &Plan,
) {
    if let Some(target) = &plan.marking {
        state.marking.remove(target);
    }
    if let Some(folder) = &plan.adding {
        state.adding.remove(folder);
    }
}

pub(super) fn announce(
    plan: &Plan,
    outcome: &OutcomeSink,
) {
    if let Some(folder) = &plan.adding {
        outcome(Outcome::Added(folder.clone()));
    }
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use std::sync::{Arc, Mutex, OnceLock, Weak};

    use daemonapi::{Call, Frame};
    use protocol::DaemonTransport;
    use serde_json::json;
    use sidebar::{Command, DropMode, OperationId, Project, ProjectId, Row, RowId};
    use tokio::task::JoinHandle;

    use super::*;
    use crate::model::live::{ChangeSignal, HostSpec};
    use crate::model::sidebar::plan::execution::planner::plan;
    use crate::model::sidebar::plan::execution::runner::run;
    use crate::model::sidebar::reads::{projects, space_theme, tree};
    use crate::test_support::{
        FakeDaemon, FakeFiles, SlowDaemon, frames, local, quiet, slot_on, state,
    };

    const FOLDER: &str = "/w/app";
    const PLACEMENT: &str = "/v1/spaces/p/threads/t/placement";

    type Seen = Arc<Mutex<Vec<bool>>>;

    fn watched_hub(state: State) -> (Arc<Hub>, Seen) {
        let hub_of = Arc::new(OnceLock::<Weak<Hub>>::new());
        let seen = Arc::new(Mutex::new(Vec::new()));
        let (reader, heard) = (Arc::clone(&hub_of), Arc::clone(&seen));
        let signal: ChangeSignal = Arc::new(move || {
            let hub = reader.get().and_then(Weak::upgrade);
            let adding = hub.map(|hub| hub.read(|state| state.adding.contains(FOLDER)));
            heard.lock().unwrap().extend(adding);
        });
        let hub = Hub::new(state, signal);
        hub_of.set(Arc::downgrade(&hub)).unwrap();
        (hub, seen)
    }

    fn moved_under(parent: &str) -> Plan {
        let placing = crate::model::live::Placing {
            row: "t".into(),
            under: parent.into(),
            parent: parent.into(),
            index: 0,
            following: Vec::new(),
        };
        Plan::of("local", Vec::new()).intending(crate::model::live::Intent::ThreadPlaced {
            thread: "t".into(),
            placing,
        })
    }

    #[test]
    fn a_move_put_back_is_let_go_once_the_one_before_it_is_refused() {
        let (mut state, _) = state();
        let [away, back] = ["f", "bo"].map(moved_under);
        let first = hold(&mut state, &away).unwrap();
        let second = hold(&mut state, &back).unwrap();
        answered(&mut state, ("local", second), &Ok(Value::Null));
        assert_eq!(state.intents.placings("local").len(), 2, "kept in order");
        answered(&mut state, ("local", first), &Err(PlanError::NoSpaceOpen));
        assert_eq!(state.intents.placings("local").len(), 0, "none sticks");
    }

    type Listed = (usize, Vec<(RowId, u8)>);

    fn listed(state: &State) -> Listed {
        let rows = tree(state, &ProjectId::from("p")).rows;
        let order = rows.iter().map(|row| (row.id.clone(), row.depth)).collect();
        (state.intents.placings("local").len(), order)
    }

    fn listed_by(reader: &Weak<Hub>) -> Option<Listed> {
        reader.upgrade().map(|hub| hub.read(listed))
    }

    #[tokio::test]
    async fn a_refused_move_is_taken_back_before_the_refusal_is_told() {
        let (state, daemon) = state();
        let refusal = r#"{"success":false,"error":"still working","code":"tree_subtree_working"}"#;
        daemon.answer(("PATCH", PLACEMENT), 409, refusal);
        let before = listed(&state);
        let drop = Command::Drop {
            row: RowId::from("t"),
            target: RowId::from("f"),
            mode: DropMode::Into,
        };
        let plan = plan((&state, &FakeFiles::default()), Follower::MAIN, &drop).unwrap();
        let (hub, _) = watched_hub(state);
        let reader = Arc::downgrade(&hub);
        let told = Arc::new(Mutex::new(Vec::new()));
        let keep = Arc::clone(&told);
        let sink: OutcomeSink =
            Arc::new(move |outcome| keep.lock().unwrap().push((outcome, listed_by(&reader))));
        run(&hub, plan, &sink).await;
        let refused = Outcome::Refused {
            title: "Move".into(),
            reason: "still working".into(),
        };
        assert_eq!(*told.lock().unwrap(), [(refused, Some(before))]);
    }

    #[tokio::test]
    async fn a_folder_is_adding_while_its_request_runs_and_announced_only_once_added() {
        let (state, daemon) = state();
        daemon.ok("POST", "/v1/spaces", "{}");
        daemon.answer(("POST", "/v1/refused"), 500, r#"{"error":"no"}"#);
        let (hub, seen) = watched_hub(state);
        let outcomes = Arc::new(Mutex::new(Vec::new()));
        let keep = Arc::clone(&outcomes);
        let sink: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        let plan = |path: &str| Plan::of("local", vec![Call::post(path)]).adding(FOLDER);
        run(&hub, plan("/v1/spaces"), &sink).await;
        run(&hub, plan("/v1/refused"), &sink).await;
        assert_eq!(*seen.lock().unwrap(), [true, false, true, false]);
        let added: Vec<_> = outcomes
            .lock()
            .unwrap()
            .iter()
            .filter(|outcome| matches!(outcome, Outcome::Added(_)))
            .cloned()
            .collect();
        assert_eq!(
            added,
            [Outcome::Added(FOLDER.into())],
            "the refused add stays open"
        );
    }

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","actions":["#,
        r#"{"id":"git.retry","surface":"row","placement":"hover","on":"stated","#,
        r#""label":"Retry","retry":true}]}]}"#,
    );
    const RECORDS: &str = concat!(
        r#"{"extensions":[{"id":"git","desired":"enabled","state":"running","version":"1"}],"#,
        r#""safeMode":{"active":false,"blamed":[]}}"#,
    );

    fn entity(
        (kind, id): (&str, &str),
        version: u64,
        data: Value,
    ) -> Frame {
        let scope = match kind {
            "space" => "spaces",
            "operation" => "operations",
            _ => "space:p",
        };
        Frame::Entity {
            scope: scope.into(),
            kind: kind.into(),
            id: id.into(),
            v: version,
            data: Some(data),
            gone: false,
        }
    }

    fn row_of(
        kind: &str,
        id: &str,
        data: Value,
    ) -> Frame {
        entity((kind, id), 2, data)
    }

    fn create_op(
        id: &str,
        thread: &str,
        state: &str,
    ) -> Value {
        json!({"id": id, "kind": "thread.create", "state": state, "spaceId": "p",
            "threadId": thread, "label": format!("Create {thread}")})
    }

    fn failed_folder(kind: &str) -> Value {
        json!({"id": "x", "spaceId": "p", "owner": "git", "forThread": "xo",
            "style": {"titleFrom": "label", "label": "broken"},
            "state": {"kind": kind, "operation": "boot"}})
    }

    fn extra_frames() -> Vec<Frame> {
        vec![
            row_of("folder", "x", failed_folder("failed")),
            row_of(
                "thread",
                "bo",
                json!({"thread": "bo", "spaceId": "p", "folderId": "b",
                "title": "Idea", "pendingMove": "away"}),
            ),
            entity(("operation", "o1"), 1, create_op("o1", "n1", "failed")),
            entity(("operation", "o2"), 1, create_op("o2", "n2", "failed")),
        ]
    }

    struct Rig {
        hub: Arc<Hub>,
        daemon: Arc<SlowDaemon>,
    }

    async fn rig(path: &str) -> Rig {
        let inner = FakeDaemon::shared();
        inner.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        inner.ok("GET", "/v1/extensions", RECORDS);
        inner.ok("GET", "/v1/permissions", "[]");
        inner.ok("GET", "/v1/settings", "[]");
        let daemon = SlowDaemon::holding(inner, path);
        let transport: Arc<dyn DaemonTransport> = Arc::<SlowDaemon>::clone(&daemon);
        let spec = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let slot = slot_on(spec, daemonapi::Client::new(transport, local()));
        slot.extensions.connect().await.unwrap();
        let mut state = State::new(vec![slot]);
        for frame in frames().into_iter().chain(extra_frames()) {
            state.apply("local", frame);
        }
        Rig {
            hub: Hub::new(state, quiet()),
            daemon,
        }
    }

    fn seen(state: &State) -> String {
        let named = |space: Project| {
            let theme = space_theme(state, &space.id).unwrap_or_default();
            format!("{} {theme}", space.name)
        };
        let names = projects(state).into_iter().map(named);
        let line = |row: Row| {
            let actions: Vec<_> = row
                .actions
                .iter()
                .map(|action| action.id.as_str())
                .collect();
            format!(
                "{} {} {} {:?} {:?} {actions:?}",
                row.id.as_str(),
                row.depth,
                row.label,
                row.operation.map(|operation| operation.phase),
                row.pending_move,
            )
        };
        let rows = tree(state, &ProjectId::from("p"))
            .rows
            .into_iter()
            .map(line);
        names.chain(rows).collect::<Vec<_>>().join("\n")
    }

    type Confirms = fn(&str) -> Frame;

    struct Shown {
        command: fn() -> Command,
        path: &'static str,
        confirms: Confirms,
    }

    fn rename(row: &str) -> Command {
        Command::Rename {
            row: RowId::from(row),
            name: "Renamed".into(),
        }
    }

    fn drop_on(
        row: &str,
        target: &str,
        mode: DropMode,
    ) -> Command {
        Command::Drop {
            row: RowId::from(row),
            target: RowId::from(target),
            mode,
        }
    }

    const CASES: [Shown; 11] = [
        Shown {
            command: || rename("f"),
            path: "/v1/spaces/p/folders/f",
            confirms: |_| {
                row_of(
                    "folder",
                    "f",
                    json!({"id": "f", "spaceId": "p",
                "parentId": "r", "style": {"label": "Renamed"}}),
                )
            },
        },
        Shown {
            command: || rename("t"),
            path: "/v1/spaces/p/threads/t/rename",
            confirms: |_| {
                row_of(
                    "thread",
                    "t",
                    json!({"thread": "t", "spaceId": "p",
                "folderId": "b", "parentThreadId": "bo", "title": "Renamed",
                "createdAt": "2026-01-03T00:00:00Z"}),
                )
            },
        },
        Shown {
            command: || Command::RenameProject {
                project: ProjectId::from("p"),
                name: "Renamed".into(),
            },
            path: "/v1/spaces/p",
            confirms: |_| {
                entity(
                    ("space", "p"),
                    2,
                    json!({"id": "p", "name": "Renamed", "root": "/home/demo"}),
                )
            },
        },
        Shown {
            command: || Command::SetSpaceTheme {
                project: ProjectId::from("p"),
                theme: "{}".into(),
            },
            path: "/v1/spaces/p",
            confirms: |_| {
                entity(
                    ("space", "p"),
                    2,
                    json!({"id": "p", "name": "Demo", "root": "/home/demo", "theme": "{}"}),
                )
            },
        },
        Shown {
            command: || drop_on("t", "f", DropMode::Into),
            path: "/v1/spaces/p/threads/t/placement",
            confirms: |_| {
                row_of(
                    "thread",
                    "t",
                    json!({"thread": "t", "spaceId": "p",
                "folderId": "f", "title": "Thread", "createdAt": "2026-01-03T00:00:00Z"}),
                )
            },
        },
        Shown {
            command: || drop_on("f", "bo", DropMode::After),
            path: "/v1/spaces/p/folders/f",
            confirms: |_| {
                row_of(
                    "folder",
                    "f",
                    json!({"id": "f", "spaceId": "p",
                "parentId": "r", "order": 1, "style": {"label": "Stuff"}}),
                )
            },
        },
        Shown {
            command: || Command::CreateFolder(Some(RowId::from("f"))),
            path: "/v1/spaces/p/folders",
            confirms: |id| {
                row_of(
                    "folder",
                    id,
                    json!({"id": id, "spaceId": "p",
                "parentId": "f", "style": {"label": "New folder"}}),
                )
            },
        },
        Shown {
            command: || Command::RetryOperation(OperationId::from("o1")),
            path: "/v1/spaces/p/threads/n1/retry",
            confirms: |_| entity(("operation", "o1"), 2, create_op("o1", "n1", "running")),
        },
        Shown {
            command: || Command::RunRowAction {
                row: RowId::from("xo"),
                extension: "git".into(),
                action: "git.retry".into(),
            },
            path: "/v1/spaces/p/folders/x/retry",
            confirms: |_| row_of("folder", "x", failed_folder("busy")),
        },
        Shown {
            command: || Command::Dismiss(RowId::from("n2")),
            path: "/v1/operations/o2",
            confirms: |_| {
                let mut dismissed = create_op("o2", "n2", "failed");
                dismissed["dismissed"] = json!(true);
                entity(("operation", "o2"), 2, dismissed)
            },
        },
        Shown {
            command: || Command::CancelMove(RowId::from("bo")),
            path: "/v1/spaces/p/threads/bo/move/cancel",
            confirms: |_| {
                row_of(
                    "thread",
                    "bo",
                    json!({"thread": "bo", "spaceId": "p",
                "folderId": "b", "title": "Idea"}),
                )
            },
        },
    ];

    const REFUSAL: &str = r#"{"success":false,"error":"not now"}"#;

    #[derive(Clone, Copy, Debug)]
    enum Order {
        Refused,
        AnswerFirst,
        FrameFirst,
    }

    struct Sent {
        rig: Rig,
        run: JoinHandle<()>,
        outcomes: Heard,
        id: String,
        before: String,
    }

    type Heard = Arc<Mutex<Vec<Outcome>>>;

    fn script(
        rig: &Rig,
        call: (&'static str, &'static str),
        order: Order,
    ) {
        match order {
            Order::Refused => rig.daemon.inner().answer(call, 409, REFUSAL),
            _ => rig.daemon.inner().ok(call.0, call.1, "{}"),
        }
    }

    async fn send(
        case: &Shown,
        order: Order,
    ) -> Sent {
        let rig = rig(case.path).await;
        for method in ["PATCH", "POST", "DELETE"] {
            script(&rig, (method, case.path), order);
        }
        let before = rig.hub.read(seen);
        let plan = rig
            .hub
            .read(|state| {
                plan(
                    (state, &FakeFiles::default()),
                    Follower::MAIN,
                    &(case.command)(),
                )
            })
            .unwrap();
        let id = plan.calls[0]
            .body
            .as_ref()
            .and_then(|body| body["id"].as_str())
            .unwrap_or_default()
            .to_owned();
        let outcomes = Heard::default();
        let keep = Arc::clone(&outcomes);
        let sink: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        let hub = Arc::clone(&rig.hub);
        let run = tokio::spawn(async move { run(&hub, plan, &sink).await });
        rig.daemon.until_asked().await;
        Sent {
            rig,
            run,
            outcomes,
            id,
            before,
        }
    }

    async fn shows_at_once_and_settles(
        case: &Shown,
        order: Order,
    ) {
        let sent = send(case, order).await;
        let hub = Arc::clone(&sent.rig.hub);
        let shown = hub.read(seen);
        assert_ne!(shown, sent.before, "{} {order:?}: at once", case.path);
        let frame = (case.confirms)(&sent.id);
        if matches!(order, Order::FrameFirst) {
            assert_after(&hub, frame.clone(), (&shown, case.path));
        }
        sent.rig.daemon.release();
        sent.run.await.unwrap();
        if matches!(order, Order::Refused) {
            return assert_reverted((&hub, &sent.outcomes), (case.path, &sent.before));
        }
        assert_held(&hub, &shown, (case.path, order));
        if matches!(order, Order::AnswerFirst) {
            assert_after(&hub, frame, (&shown, case.path));
        }
        assert_record_rules(&hub, case, &shown);
    }

    fn assert_held(
        hub: &Hub,
        shown: &str,
        (path, order): (&str, Order),
    ) {
        assert_eq!(hub.read(seen), shown, "{path} {order:?}: held");
    }

    fn assert_after(
        hub: &Hub,
        frame: Frame,
        (shown, path): (&str, &str),
    ) {
        hub.apply("local", frame);
        assert_eq!(hub.read(seen), shown, "{path}: no flicker");
    }

    fn assert_record_rules(
        hub: &Hub,
        case: &Shown,
        shown: &str,
    ) {
        hub.apply("local", later(case));
        assert_ne!(hub.read(seen), shown, "{}: the record", case.path);
    }

    fn assert_reverted(
        (hub, outcomes): (&Hub, &Heard),
        (path, before): (&str, &str),
    ) {
        assert_eq!(hub.read(seen), before, "{path}: reverted");
        let said = format!("{:?}", outcomes.lock().unwrap());
        assert!(said.contains("not now"), "{path}: {said}");
    }

    fn later(case: &Shown) -> Frame {
        match (case.command)() {
            Command::RenameProject { .. } | Command::SetSpaceTheme { .. } => {
                entity(("space", "p"), 3, json!({"id": "p", "name": "Later"}))
            },
            _ => row_of(
                "folder",
                "later",
                json!({"id": "later", "spaceId": "p", "style": {"label": "Later"}}),
            ),
        }
    }

    const TO_STUFF: [fn() -> Command; 2] = [
        || drop_on("t", "f", DropMode::Into),
        || Command::MoveTo {
            row: RowId::from("t"),
            target: RowId::from("f"),
        },
    ];

    fn thread_told(
        version: u64,
        place: &Value,
    ) -> Frame {
        let mut data = json!({"thread": "t", "spaceId": "p", "title": "Thread"});
        let fields = data.as_object_mut().unwrap();
        fields.extend(place.as_object().unwrap().clone());
        entity(("thread", "t"), version, data)
    }

    fn thread_line(state: &State) -> String {
        let rows = seen(state);
        let own = rows.lines().find(|line| line.starts_with("t "));
        own.unwrap_or_default().to_owned()
    }

    async fn waits_where_it_was_put(command: fn() -> Command) {
        let case = Shown {
            command,
            path: "/v1/spaces/p/threads/t/placement",
            confirms: |_| thread_told(3, &json!({"folderId": "f"})),
        };
        let sent = send(&case, Order::AnswerFirst).await;
        let hub = Arc::clone(&sent.rig.hub);
        let shown = hub.read(thread_line);
        sent.rig.daemon.release();
        sent.run.await.unwrap();
        let old = json!({"folderId": "b", "parentThreadId": "bo"});
        let mut queued = old.clone();
        queued["movingTo"] = json!({"folderId": "f", "order": 0});
        hub.apply("local", thread_told(2, &queued));
        let waiting = shown.replace("None []", r#"Some("Stuff") []"#);
        assert_ne!(waiting, shown);
        assert_eq!(hub.read(thread_line), waiting, "it waits");
        let (mut restarted, _) = state();
        let before = thread_line(&restarted);
        restarted.apply("local", thread_told(2, &queued));
        assert_eq!(thread_line(&restarted), waiting, "after a restart");
        restarted.apply("local", thread_told(3, &old));
        assert_eq!(thread_line(&restarted), before, "called off");
        hub.apply("local", (case.confirms)(&sent.id));
        assert_eq!(hub.read(thread_line), shown, "it has moved");
    }

    #[tokio::test]
    async fn a_queued_move_waits_at_its_destination_until_it_is_done() {
        waits_where_it_was_put(TO_STUFF[0]).await;
        waits_where_it_was_put(TO_STUFF[1]).await;
    }

    async fn in_every_order(case: &Shown) {
        for order in [Order::Refused, Order::AnswerFirst, Order::FrameFirst] {
            shows_at_once_and_settles(case, order).await;
        }
    }

    async fn each_in_every_order(cases: &[Shown]) {
        for case in cases {
            in_every_order(case).await;
        }
    }

    #[tokio::test]
    async fn every_edit_shows_before_the_answer_and_ends_as_the_daemon_says() {
        each_in_every_order(&CASES).await;
    }
}
