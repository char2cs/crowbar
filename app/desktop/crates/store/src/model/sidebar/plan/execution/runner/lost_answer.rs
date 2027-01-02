use sidebar::{OperationPhase, RowId};

use crate::model::live::fleet::host_stream::scope::scope_wire::wanted_scopes;
use crate::model::live::{HostSlot, Hub, Outcome, OutcomeSink, Placing, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::runner::begun::Begun;
use crate::model::sidebar::plan::execution::runner::hold;
use crate::model::sidebar::rows::spaces::pending::phase_of;

pub(super) async fn leave_to_the_list(
    hub: &Hub,
    begun: &Begun,
    outcome: &OutcomeSink,
) {
    hub.edit(|state| owe(state, &begun.plan.host));
    hub.until(|state| is_heard_anew(state, &begun.plan).then_some(()))
        .await;
    let told = hub.read(|state| row_back(state, &begun.plan));
    hub.edit(|state| let_go(state, begun));
    if let Some(told) = told {
        outcome(told);
    }
}

fn owe(
    state: &mut State,
    host: &str,
) {
    if let Some(slot) = state.host_mut(host) {
        slot.owe_list();
    }
}

fn is_heard_anew(
    state: &State,
    plan: &Plan,
) -> bool {
    let Some(slot) = slot_of(state, &plan.host) else {
        return true;
    };
    slot.store.is_whole(&wanted_scopes(state, &plan.host))
        && operation_of(slot, plan) != Some(OperationPhase::Running)
}

fn slot_of<'a>(
    state: &'a State,
    host: &str,
) -> Option<&'a HostSlot> {
    state.hosts.iter().find(|slot| slot.spec.id == host)
}

fn operation_of(
    slot: &HostSlot,
    plan: &Plan,
) -> Option<OperationPhase> {
    let operation = plan.calls.iter().find_map(|call| call.operation())?;
    phase_of(slot.store.operations.get(operation)?)
}

fn row_back(
    state: &State,
    plan: &Plan,
) -> Option<Outcome> {
    let Some(row) = plan.removal.clone() else {
        let placing = plan.intent.as_ref()?.placing();
        return placing.map(moved).map(Outcome::MoveUnanswered);
    };
    let slot = slot_of(state, &plan.host);
    let Some(OperationPhase::Failed { reason }) = slot.and_then(|slot| operation_of(slot, plan))
    else {
        return Some(Outcome::RowKept(row));
    };
    Some(Outcome::RemovalRefused { row, reason })
}

fn moved(placing: &Placing) -> RowId {
    RowId::from(placing.row.as_str())
}

fn let_go(
    state: &mut State,
    begun: &Begun,
) {
    if let Some(ticket) = begun.ticket {
        state.intents.refuse(ticket, None);
    }
    if let Some(row) = &begun.plan.pending {
        state.drop_local(&row.id);
    }
    hold::release(state, &begun.plan);
}

#[cfg(test)]
mod tests {
    use std::pin::pin;
    use std::sync::{Arc, Mutex};
    use std::task::Poll;

    use daemonapi::Frame;
    use serde_json::{Value, json};
    use sidebar::{Command, DropMode, ModalClose, ProjectId, Row};

    use super::*;
    use crate::model::live::{Follower, HostSpec, LinkState};
    use crate::model::sidebar::plan::execution::planner::plan;
    use crate::model::sidebar::plan::execution::runner::run;
    use crate::model::sidebar::reads::tree;
    use crate::test_support::rigs::stream_rig::{
        Peer, READY, Rig as Stream, SYNCED, pair, project, send_all, start_on,
    };
    use crate::test_support::{FakeDaemon, FakeFiles, frames, state_on};

    const HOST: &str = "devbox";

    struct Rig {
        hub: Arc<Hub>,
        daemon: Arc<FakeDaemon>,
        told: Arc<Mutex<Vec<Outcome>>>,
    }

    fn rig() -> Rig {
        let (mut state, daemon) = state_on(HostSpec {
            id: HOST.into(),
            name: HOST.into(),
            endpoint: Some("10.0.0.2:4747".into()),
        });
        state.link(HOST, LinkState::Live);
        Rig {
            hub: Hub::new(state, Arc::new(|| {})),
            daemon,
            told: Arc::default(),
        }
    }

    fn synced(scope: &str) -> Frame {
        Frame::Synced {
            scope: scope.into(),
            unread: Vec::new(),
        }
    }

    fn operation(
        state: &str,
        version: u64,
    ) -> Frame {
        let error = json!({"code": "conflict", "message": "work at risk"});
        let data = json!({"id": "op-1", "kind": "git.discard", "state": state, "spaceId": "p",
            "folderId": "f", "error": error});
        Frame::Entity {
            scope: "operations".into(),
            kind: "operation".into(),
            id: "op-1".into(),
            v: version,
            data: Some(data),
            gone: false,
        }
    }

    fn named(row: Row) -> (String, String) {
        (row.id.as_str().to_owned(), row.label)
    }

    impl Rig {
        fn sink(&self) -> OutcomeSink {
            let told = Arc::clone(&self.told);
            Arc::new(move |outcome| told.lock().unwrap().push(outcome))
        }

        fn planned(
            &self,
            command: &Command,
        ) -> Plan {
            self.hub
                .read(|state| plan((state, &FakeFiles::default()), Follower::MAIN, command))
                .unwrap()
        }

        fn losing(
            &self,
            command: &Command,
        ) -> Plan {
            let plan = self.planned(command);
            let call = &plan.calls[0];
            let asked = (call.method, call.path.as_str());
            self.daemon.proxied(asked, 502, protocol::ANSWER_LOST);
            plan
        }

        fn rows(&self) -> Vec<(String, String)> {
            let space = ProjectId::from("p");
            let rows = self.hub.read(|state| tree(state, &space).rows);
            rows.into_iter().map(named).collect()
        }

        fn go_away(&self) {
            self.hub
                .edit(|state| state.hosts[0].store.abandon_snapshot());
            self.hub.edit(|state| state.link(HOST, LinkState::Down));
        }

        fn come_back(
            &self,
            listed: impl IntoIterator<Item = Frame>,
        ) {
            self.hub.edit(|state| state.link(HOST, LinkState::Live));
            self.hub.edit(|state| state.begin_snapshot(HOST));
            let frames = listed.into_iter();
            frames.for_each(|frame| self.hub.apply(HOST, frame));
        }

        fn told(&self) -> Vec<Outcome> {
            std::mem::take(&mut *self.told.lock().unwrap())
        }

        async fn lose(
            &self,
            command: &Command,
            listed: Vec<Frame>,
        ) -> Vec<Outcome> {
            let plan = self.losing(command);
            let sink = self.sink();
            let mut running = pin!(run(&self.hub, plan, &sink));
            assert!(waits(running.as_mut()).await, "{command:?}");
            self.go_away();
            assert!(waits(running.as_mut()).await, "{command:?}");
            assert_eq!(self.told(), [], "{command:?}: nothing is said while away");
            self.come_back(listed);
            running.await;
            self.told()
        }
    }

    async fn waits(mut running: std::pin::Pin<&mut impl Future<Output = ()>>) -> bool {
        std::future::poll_fn(|cx| Poll::Ready(running.as_mut().poll(cx).is_pending())).await
    }

    fn whole() -> Vec<Frame> {
        frames().into_iter().chain([synced("operations")]).collect()
    }

    fn whole_without(gone: &str) -> Vec<Frame> {
        let is_gone = |frame: &Frame| matches!(frame, Frame::Entity { id, .. } if id == gone);
        let mut listed = whole();
        listed.retain(|frame| !is_gone(frame));
        listed
    }

    fn space_named() -> Command {
        Command::RenameProject {
            project: ProjectId::from("p"),
            name: "Renamed".into(),
        }
    }

    fn space_themed() -> Command {
        Command::SetSpaceTheme {
            project: ProjectId::from("p"),
            theme: "{}".into(),
        }
    }

    fn actions() -> [(Command, Vec<Outcome>); 7] {
        let row = || RowId::from("t");
        let drop = Command::Drop {
            row: row(),
            target: RowId::from("f"),
            mode: DropMode::Into,
        };
        let rename = Command::Rename {
            row: row(),
            name: "Renamed".into(),
        };
        [
            (Command::CommitRemoval(row()), vec![Outcome::RowKept(row())]),
            (drop, vec![Outcome::MoveUnanswered(row())]),
            (rename, Vec::new()),
            (Command::KillAgent(RowId::from("bo")), Vec::new()),
            (space_named(), Vec::new()),
            (space_themed(), Vec::new()),
            (Command::CreateFolder(Some(RowId::from("f"))), Vec::new()),
        ]
    }

    async fn an_action_whose_answer_was_lost_is_told_by_the_next_whole_list() {
        for (command, ends) in actions() {
            let rig = rig();
            let before = rig.rows();
            assert_eq!(rig.lose(&command, whole()).await, ends, "{command:?}");
            assert_eq!(rig.rows(), before, "{command:?}: the list is the truth");
        }
    }

    async fn what_was_shown_ahead_stays_until_the_list_is_heard_anew() {
        let rig = rig();
        let before = rig.rows();
        let [_, (drop, _), ..] = actions();
        let plan = rig.losing(&drop);
        let sink = rig.sink();
        let mut running = pin!(run(&rig.hub, plan, &sink));
        waits(running.as_mut()).await;
        let moved = rig.rows();
        assert_ne!(moved, before);
        rig.go_away();
        assert!(waits(running.as_mut()).await);
        assert_eq!(rig.rows(), moved);
        rig.come_back(frames());
        assert!(
            waits(running.as_mut()).await,
            "the operations are not listed"
        );
        rig.hub.apply(HOST, synced("operations"));
        running.await;
        assert_eq!(rig.rows(), before);
    }

    fn is_whole(state: &State) -> Option<()> {
        let wanted = wanted_scopes(state, "local");
        state.hosts[0].store.is_whole(&wanted).then_some(())
    }

    async fn asked(
        peer: &mut Peer,
        scope: &str,
    ) {
        let asked = peer.requests.recv().await.unwrap();
        assert_eq!(asked, format!(r#"{{"op":"sub","scope":"{scope}"}}"#));
    }

    async fn listed(
        peer: &mut Peer,
        frames: &[&str],
    ) {
        asked(peer, "spaces").await;
        send_all(peer, [&project("p"), SYNCED]).await;
        asked(peer, "operations").await;
        asked(peer, "space:p").await;
        for frame in frames {
            peer.frames.send((*frame).to_owned()).await.unwrap();
        }
    }

    const FOLDER: &str = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"f","v":1,"data":{"id":"f","spaceId":"p"}}"#;
    const TREE: &str = r#"{"t":"synced","scope":"space:p"}"#;
    const OPERATIONS: &str = r#"{"t":"synced","scope":"operations"}"#;

    fn refusal_of(operation: &str) -> String {
        let data = json!({"id": operation, "kind": "folder.delete", "state": "failed",
            "spaceId": "p", "folderId": "f", "error": {"code": "locked", "message": "it is busy"}});
        json!({"t": "entity", "scope": "operations", "kind": "operation", "id": operation,
            "v": 1, "data": data})
        .to_string()
    }

    async fn living(daemon: Arc<FakeDaemon>) -> (Rig, Stream, Peer) {
        let (connection, mut peer) = pair();
        let stream = start_on(vec![connection], Arc::clone(&daemon));
        peer.frames.send(READY.to_owned()).await.unwrap();
        listed(&mut peer, &[OPERATIONS, FOLDER, TREE]).await;
        stream.hub.until(is_whole).await;
        let rig = Rig {
            hub: Arc::clone(&stream.hub),
            daemon,
            told: Arc::default(),
        };
        (rig, stream, peer)
    }

    async fn a_removal_lost_on_a_living_connection_is_told_by_the_list_it_asks_for() {
        let (rig, _stream, mut peer) = living(FakeDaemon::shared()).await;
        let row = RowId::from("f");
        let removal = rig.losing(&Command::CommitRemoval(row.clone()));
        let refused = refusal_of(removal.calls[0].operation().unwrap());
        let sink = rig.sink();
        let mut running = pin!(run(&rig.hub, removal, &sink));
        assert!(waits(running.as_mut()).await);
        listed(&mut peer, &[&refused, OPERATIONS, FOLDER]).await;
        assert!(waits(running.as_mut()).await, "the tree is not whole");
        peer.frames.send(TREE.to_owned()).await.unwrap();
        running.await;
        let reason = "it is busy".to_owned();
        assert_eq!(rig.told(), [Outcome::RemovalRefused { row, reason }]);
    }

    async fn a_removal_that_was_done_after_all_leaves_no_word_and_no_row() {
        let rig = rig();
        let removal = Command::CommitRemoval(RowId::from("t"));
        let told = rig.lose(&removal, whole_without("t")).await;
        assert_eq!(told, [Outcome::RowKept(RowId::from("t"))]);
        assert!(rig.rows().iter().all(|(id, _)| id != "t"));
    }

    fn discard() -> Command {
        Command::CloseModal(Box::new(ModalClose {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.discard".into(),
            operation: "op-1".into(),
            values: None::<Value>,
            consent: None,
            resume_consent: None,
        }))
    }

    async fn a_removal_the_computer_refused_brings_its_own_reason_once_it_has_ended() {
        let rig = rig();
        let plan = rig.losing(&discard());
        let sink = rig.sink();
        let mut running = pin!(run(&rig.hub, plan, &sink));
        assert!(waits(running.as_mut()).await);
        rig.go_away();
        let listed = frames().into_iter();
        rig.come_back(listed.chain([operation("running", 1), synced("operations")]));
        assert!(waits(running.as_mut()).await, "it is still being removed");
        assert_eq!(rig.told(), []);
        rig.hub.apply(HOST, operation("failed", 2));
        running.await;
        let refused = Outcome::RemovalRefused {
            row: RowId::from("f"),
            reason: "work at risk".into(),
        };
        assert_eq!(rig.told(), [refused]);
    }

    async fn a_computer_that_is_forgotten_ends_the_wait() {
        let rig = rig();
        let removal = rig.losing(&Command::CommitRemoval(RowId::from("t")));
        let sink = rig.sink();
        let mut running = pin!(run(&rig.hub, removal, &sink));
        assert!(waits(running.as_mut()).await);
        rig.hub.edit(|state| state.hosts.clear());
        running.await;
        assert_eq!(rig.told(), [Outcome::RowKept(RowId::from("t"))]);
    }

    async fn a_computer_that_was_never_reached_is_said_at_once() {
        let rig = rig();
        let removal = rig.planned(&Command::CommitRemoval(RowId::from("t")));
        let call = &removal.calls[0];
        let asked = (call.method, call.path.as_str());
        rig.daemon.proxied(asked, 503, protocol::HOST_UNREACHABLE);
        run(&rig.hub, removal, &rig.sink()).await;
        let refused = Outcome::RemovalRefused {
            row: RowId::from("t"),
            reason: "the remote host is unreachable".into(),
        };
        assert_eq!(rig.told(), [refused]);
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 7] = [
        || Box::pin(a_removal_lost_on_a_living_connection_is_told_by_the_list_it_asks_for()),
        || Box::pin(an_action_whose_answer_was_lost_is_told_by_the_next_whole_list()),
        || Box::pin(what_was_shown_ahead_stays_until_the_list_is_heard_anew()),
        || Box::pin(a_removal_that_was_done_after_all_leaves_no_word_and_no_row()),
        || Box::pin(a_removal_the_computer_refused_brings_its_own_reason_once_it_has_ended()),
        || Box::pin(a_computer_that_is_forgotten_ends_the_wait()),
        || Box::pin(a_computer_that_was_never_reached_is_said_at_once()),
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn a_lost_answer_claims_nothing() {
        run_all().await;
    }
}
