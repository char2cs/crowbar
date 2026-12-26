use crate::extensions::ActionCall;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::model::live::{HeldAction, Intent, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::reads::slot_of;

pub(crate) fn tracked(
    state: &State,
    plan: Plan,
    (asked, row): (&ActionCall, Option<&str>),
) -> Plan {
    let named = (asked.extension.as_str(), asked.action.as_str());
    let call = plan.calls.first().cloned();
    let Some((call, space)) = call.zip(asked.target.space.clone()) else {
        return plan;
    };
    let entries = slot_of(state, &plan.host).map(|slot| slot.extensions.entries());
    let held = HeldAction {
        id: daemonapi::Uuid::random().to_string(),
        extension: asked.extension.clone(),
        label: label_of(entries.as_deref().unwrap_or_default(), named),
        row: row.map(str::to_owned),
        space,
        call,
        failure: None,
    };
    plan.intending(Intent::ActionRun(Box::new(held)))
}

pub(crate) fn again(
    host: &str,
    action: &HeldAction,
) -> Plan {
    let followed = Followed::new(&action.extension, Some(&action.space));
    let held = HeldAction {
        failure: None,
        ..action.clone()
    };
    Plan::of(host, vec![action.call.clone()])
        .then(After::FollowUp(followed))
        .intending(Intent::ActionRun(Box::new(held)))
}

fn label_of(
    entries: &[EntryView],
    (extension, action): (&str, &str),
) -> String {
    let declared = entries
        .iter()
        .filter(|entry| entry.id == extension)
        .flat_map(|entry| &entry.actions)
        .find(|decl| decl.id == action && !decl.label.is_empty());
    declared.map_or_else(|| action.to_owned(), |decl| titled(&decl.label))
}

fn titled(label: &str) -> String {
    label.trim_end_matches(['…', '.']).to_owned()
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use std::sync::{Arc, Mutex};

    use daemonapi::Frame;
    use protocol::DaemonTransport;
    use serde_json::{Value, json};
    use sidebar::{
        Activity, Command, OperationId, OperationPhase, OwnerValues, ProjectId, RowId,
        SpaceOperation,
    };

    use crate::model::live::{HostSpec, Hub, Outcome, OutcomeSink, State};
    use crate::model::sidebar::plan::Plan;
    use crate::model::sidebar::plan::execution::planner::plan;
    use crate::model::sidebar::plan::execution::runner::run;
    use crate::model::sidebar::reads::tree;
    use crate::test_support::{FakeDaemon, FakeFiles, SlowDaemon, frames, local, quiet, slot_on};

    const ACTION: &str = "/v1/ext/git/action";
    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","actions":["#,
        r#"{"id":"git.sync","surface":"row","placement":"menu","label":"Sync"},"#,
        r#"{"id":"git.import","surface":"space","placement":"menu","label":"Import a Repo…"}"#,
        r#"]}]}"#,
    );
    const RECORDS: &str = concat!(
        r#"{"extensions":[{"id":"git","desired":"enabled","state":"running","version":"1"}],"#,
        r#""safeMode":{"active":false,"blamed":[]}}"#,
    );
    const REFUSAL: &str = r#"{"success":false,"error":"not now"}"#;

    type Heard = Arc<Mutex<Vec<Outcome>>>;

    struct Rig {
        hub: Arc<Hub>,
        daemon: Arc<SlowDaemon>,
        heard: Heard,
    }

    async fn rig() -> Rig {
        let inner = FakeDaemon::shared();
        inner.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        inner.ok("GET", "/v1/extensions", RECORDS);
        inner.ok("GET", "/v1/permissions", "[]");
        inner.ok("GET", "/v1/settings", "[]");
        let daemon = SlowDaemon::holding(inner, ACTION);
        let transport: Arc<dyn DaemonTransport> = Arc::<SlowDaemon>::clone(&daemon);
        let spec = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let slot = slot_on(spec, daemonapi::Client::new(transport, local()));
        slot.extensions.connect().await.unwrap();
        let mut state = State::new(vec![slot]);
        for frame in frames() {
            state.apply("local", frame);
        }
        Rig {
            hub: Hub::new(state, quiet()),
            daemon,
            heard: Heard::default(),
        }
    }

    fn listening(heard: &Heard) -> OutcomeSink {
        let heard = Arc::clone(heard);
        Arc::new(move |outcome| heard.lock().unwrap().push(outcome))
    }

    async fn run_on(
        hub: Arc<Hub>,
        plan: Plan,
        sink: OutcomeSink,
    ) {
        run(&hub, plan, &sink).await;
    }

    fn shown(held: SpaceOperation) -> (String, String, OperationPhase) {
        let id = held.id.as_str().to_owned();
        (id, held.operation.label, held.operation.phase)
    }

    impl Rig {
        fn answers(
            &self,
            status: u16,
        ) {
            match status {
                200 => self.daemon.inner().ok("POST", ACTION, "{}"),
                _ => self
                    .daemon
                    .inner()
                    .answer(("POST", ACTION), status, REFUSAL),
            }
        }

        async fn send(
            &self,
            command: &Command,
        ) -> tokio::task::JoinHandle<()> {
            let plan = self
                .hub
                .read(|state| plan((state, &FakeFiles::default()), Follower::MAIN, command))
                .unwrap();
            let sink = listening(&self.heard);
            let running = tokio::spawn(run_on(Arc::clone(&self.hub), plan, sink));
            self.daemon.until_asked().await;
            running
        }

        async fn settle(
            &self,
            running: tokio::task::JoinHandle<()>,
            status: u16,
        ) {
            self.answers(status);
            self.daemon.release();
            running.await.unwrap();
        }

        async fn run_to(
            &self,
            command: &Command,
            status: u16,
        ) {
            let running = self.send(command).await;
            self.settle(running, status).await;
        }

        async fn send_without_a_call(
            &self,
            command: &Command,
        ) {
            let plan = self
                .hub
                .read(|state| plan((state, &FakeFiles::default()), Follower::MAIN, command))
                .unwrap();
            run(&self.hub, plan, &listening(&self.heard)).await;
        }

        fn row(
            &self,
            id: &str,
        ) -> (Activity, Option<OperationPhase>) {
            let rows = self
                .hub
                .read(|state| tree(state, &ProjectId::from("p")).rows);
            let row = rows.into_iter().find(|row| row.id.as_str() == id).unwrap();
            (row.activity, row.operation.map(|operation| operation.phase))
        }

        fn operation_of(
            &self,
            id: &str,
        ) -> OperationId {
            let rows = self
                .hub
                .read(|state| tree(state, &ProjectId::from("p")).rows);
            let row = rows.into_iter().find(|row| row.id.as_str() == id).unwrap();
            row.operation.and_then(|operation| operation.id).unwrap()
        }

        fn header(&self) -> Option<(String, String, OperationPhase)> {
            let tree = self.hub.read(|state| tree(state, &ProjectId::from("p")));
            tree.operation.map(shown)
        }

        fn sent(&self) -> Vec<Option<Value>> {
            let seen = self.daemon.inner().seen().into_iter();
            seen.filter(|call| call.method == "POST")
                .map(|call| call.body)
                .collect()
        }

        fn refusals(&self) -> usize {
            let heard = self.heard.lock().unwrap();
            let refused = |outcome: &&Outcome| matches!(outcome, Outcome::Refused { .. });
            heard.iter().filter(refused).count()
        }
    }

    fn sync(row: &str) -> Command {
        Command::RunRowAction {
            row: RowId::from(row),
            extension: "git".into(),
            action: "git.sync".into(),
        }
    }

    fn import() -> Command {
        Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: "git.import".into(),
            values: Box::new(OwnerValues::Given(Value::Null)),
        }
    }

    fn failed() -> OperationPhase {
        OperationPhase::Failed {
            reason: "not now".into(),
        }
    }

    const IDLE: (Activity, Option<OperationPhase>) = (Activity::Idle, None);
    const WORKING: (Activity, Option<OperationPhase>) = (Activity::Working, None);

    async fn a_row_action_spins_while_it_runs_and_leaves_nothing_once_done() {
        let rig = rig().await;
        let running = rig.send(&sync("f")).await;
        assert_eq!(rig.row("f"), WORKING);
        assert_eq!(rig.header(), None);
        rig.settle(running, 200).await;
        assert_eq!(rig.row("f"), IDLE);
    }

    async fn a_refused_row_action_stays_failed_until_dismissed() {
        let rig = rig().await;
        rig.run_to(&sync("f"), 409).await;
        assert_eq!(rig.row("f"), (Activity::Idle, Some(failed())));
        assert_eq!(rig.refusals(), 0, "the row says it");
        rig.send_without_a_call(&Command::Dismiss(RowId::from("f")))
            .await;
        assert_eq!(rig.row("f"), IDLE);
    }

    async fn a_space_item_is_the_headers_operation_until_it_is_dismissed_by_its_id() {
        let rig = rig().await;
        let running = rig.send(&import()).await;
        let (id, label, phase) = rig.header().unwrap();
        assert_eq!(
            (label.as_str(), phase),
            ("Import a Repo", OperationPhase::Running)
        );
        rig.settle(running, 409).await;
        assert_eq!(rig.header(), Some((id.clone(), label, failed())));
        let dismiss = Command::Dismiss(RowId::from(id.as_str()));
        rig.send_without_a_call(&dismiss).await;
        assert_eq!(rig.header(), None);
    }

    async fn a_retry_sends_the_same_call_again_and_success_drops_it() {
        let rig = rig().await;
        rig.run_to(&import(), 409).await;
        let (id, ..) = rig.header().unwrap();
        let retry = Command::RetryOperation(OperationId::from(id.as_str()));
        let running = rig.send(&retry).await;
        assert_eq!(
            rig.header().map(|held| held.2),
            Some(OperationPhase::Running)
        );
        rig.settle(running, 200).await;
        assert_eq!(rig.header(), None);
        let sent = rig.sent();
        assert_eq!((sent.len(), &sent[0]), (2, &sent[1]));
    }

    async fn a_refused_action_on_an_extensions_root_row_stays_with_retry_and_dismiss() {
        let rig = rig().await;
        rig.run_to(&sync("rdo"), 409).await;
        assert_eq!(rig.row("rdo"), (Activity::Idle, Some(failed())));
        assert_eq!(rig.refusals(), 0, "the row says it");
        let id = rig.operation_of("rdo");
        rig.run_to(&Command::RetryOperation(id), 409).await;
        assert_eq!(rig.sent().len(), 2, "sent again");
        assert_eq!(rig.row("rdo"), (Activity::Idle, Some(failed())));
        rig.send_without_a_call(&Command::Dismiss(RowId::from("rdo")))
            .await;
        assert_eq!(rig.row("rdo"), IDLE);
    }

    async fn a_new_run_on_a_row_forgets_its_earlier_failure() {
        let rig = rig().await;
        rig.run_to(&sync("f"), 409).await;
        rig.run_to(&sync("f"), 200).await;
        assert_eq!(rig.row("f"), IDLE);
    }

    fn cloning() -> Value {
        json!({"id": "daemon-op", "kind": "git.import", "state": "running",
            "spaceId": "p", "label": "Cloning"})
    }

    async fn a_refusal_for_want_of_approval_stays_on_the_row_and_asks_for_it() {
        let rig = rig().await;
        let running = rig.send(&sync("f")).await;
        let body = r#"{"success":false,"error":"not now","code":"needs_approval","data":{"extension":"git"}}"#;
        rig.daemon.inner().answer(("POST", ACTION), 403, body);
        rig.daemon.release();
        running.await.unwrap();
        assert_eq!(rig.row("f"), (Activity::Idle, Some(failed())));
        let asked = Outcome::NeedsApproval {
            extension: "git".into(),
            message: "not now".into(),
        };
        assert_eq!(*rig.heard.lock().unwrap(), [asked]);
    }

    fn operation_on_the_space() -> Frame {
        Frame::Entity {
            scope: "operations".into(),
            kind: "operation".into(),
            id: "daemon-op".into(),
            v: 1,
            data: Some(cloning()),
            gone: false,
        }
    }

    async fn a_daemon_operation_wins_the_header() {
        let rig = rig().await;
        let running = rig.send(&import()).await;
        rig.hub.apply("local", operation_on_the_space());
        assert_eq!(rig.header().map(|held| held.1).as_deref(), Some("Cloning"));
        rig.settle(running, 200).await;
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 8] = [
        || Box::pin(a_refusal_for_want_of_approval_stays_on_the_row_and_asks_for_it()),
        || Box::pin(a_row_action_spins_while_it_runs_and_leaves_nothing_once_done()),
        || Box::pin(a_refused_row_action_stays_failed_until_dismissed()),
        || Box::pin(a_space_item_is_the_headers_operation_until_it_is_dismissed_by_its_id()),
        || Box::pin(a_retry_sends_the_same_call_again_and_success_drops_it()),
        || Box::pin(a_refused_action_on_an_extensions_root_row_stays_with_retry_and_dismiss()),
        || Box::pin(a_new_run_on_a_row_forgets_its_earlier_failure()),
        || Box::pin(a_daemon_operation_wins_the_header()),
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn an_action_the_daemon_keeps_no_operation_for_is_shown_by_the_shell() {
        run_all().await;
    }
}
