use std::collections::BTreeMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use daemonapi::Frame;
use tokio::runtime::Handle;

use crate::footer::asking::command::Command;
use crate::footer::asking::opened::Opened;
use crate::footer::running::session::Session;
use crate::model::live::OutcomeSink;

pub(crate) struct Footers {
    handle: Handle,
    sink: OutcomeSink,
    sessions: Mutex<BTreeMap<String, Session>>,
}

impl std::fmt::Debug for Footers {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Footers")
            .field("open", &self.held().len())
            .finish_non_exhaustive()
    }
}

impl Footers {
    pub(crate) fn new(
        handle: &Handle,
        sink: OutcomeSink,
    ) -> Self {
        Self {
            handle: handle.clone(),
            sink,
            sessions: Mutex::default(),
        }
    }

    fn held(&self) -> MutexGuard<'_, BTreeMap<String, Session>> {
        self.sessions.lock().unwrap_or_else(PoisonError::into_inner)
    }

    pub(crate) fn follow(
        &self,
        wanted: Option<Opened>,
    ) {
        let mut held = self.held();
        let kept = |pane: &String, session: &Session| {
            wanted
                .as_ref()
                .is_some_and(|w| w.pane == *pane && w.question == session.question)
        };
        held.retain(|pane, session| kept(pane, session));
        let Some(opened) = wanted else {
            return;
        };
        if held.contains_key(&opened.pane) {
            return;
        }
        let pane = opened.pane.clone();
        held.insert(
            pane,
            Session::spawn(&self.handle, opened, Arc::clone(&self.sink)),
        );
    }

    pub(crate) fn hear(
        &self,
        host: &str,
        frame: &Frame,
    ) {
        let heard = |session: &&Session| session.host == host && session.question.hears(frame);
        for session in self.held().values().filter(heard) {
            session.tell(Command::Heard);
        }
    }

    pub(crate) fn retry(
        &self,
        pane: &str,
    ) {
        self.tell(pane, Command::Retry);
    }

    pub(crate) fn resend(
        &self,
        pane: &str,
    ) {
        self.tell(pane, Command::Resend);
    }

    fn tell(
        &self,
        pane: &str,
        command: Command,
    ) {
        if let Some(session) = self.held().get(pane) {
            session.tell(command);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::Client;
    use protocol::HostId;
    use tokio::sync::mpsc;

    use super::*;
    use crate::footer::asking::mode::Mode;
    use crate::footer::asking::question::Question;
    use crate::model::live::Outcome;
    use crate::test_support::FakeDaemon;

    const PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new";
    const OTHER_PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f2&mode=new";
    const CHANGED: &str = r#"{"t":"signal","scope":"space:s1","kind":"slot.changed"}"#;
    const ELSEWHERE: &str = r#"{"t":"signal","scope":"space:s2","kind":"slot.changed"}"#;

    struct Rig {
        daemon: Arc<FakeDaemon>,
        footers: Footers,
        told: mpsc::UnboundedReceiver<Outcome>,
    }

    fn rig() -> Rig {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", PATH, "[]");
        daemon.ok("GET", OTHER_PATH, "[]");
        let (sender, told) = mpsc::unbounded_channel();
        let sink: OutcomeSink = Arc::new(move |outcome| drop(sender.send(outcome)));
        Rig {
            daemon,
            footers: Footers::new(&Handle::current(), sink),
            told,
        }
    }

    fn open(
        rig: &Rig,
        folder: &str,
    ) {
        let client = Client::new(Arc::clone(&rig.daemon) as _, HostId::new("local").unwrap());
        rig.footers.follow(Some(Opened {
            pane: "p1".to_owned(),
            host: "local".to_owned(),
            client,
            question: Question::new("s1", folder, Mode::New),
        }));
    }

    async fn told(rig: &mut Rig) {
        let outcome = rig.told.recv().await;
        assert!(matches!(outcome, Some(Outcome::Footer { pane, .. }) if pane == "p1"));
    }

    #[tokio::test(start_paused = true)]
    async fn only_a_slot_change_in_the_questions_space_on_its_host_asks_again() {
        let mut rig = rig();
        open(&rig, "f1");
        told(&mut rig).await;
        rig.footers
            .hear("elsewhere", &Frame::decode(CHANGED).unwrap());
        rig.footers
            .hear("local", &Frame::decode(ELSEWHERE).unwrap());
        assert_eq!(rig.daemon.seen().len(), 1, "nothing was asked");
        rig.footers.hear("local", &Frame::decode(CHANGED).unwrap());
        told(&mut rig).await;
        assert_eq!(rig.daemon.seen().len(), 2);
    }

    #[tokio::test(start_paused = true)]
    async fn a_new_parent_replaces_the_session_and_closing_ends_it() {
        let mut rig = rig();
        open(&rig, "f1");
        told(&mut rig).await;
        open(&rig, "f1");
        open(&rig, "f2");
        told(&mut rig).await;
        let asked: Vec<String> = rig
            .daemon
            .seen()
            .into_iter()
            .map(|seen| seen.path)
            .collect();
        assert_eq!(
            asked,
            [PATH, OTHER_PATH],
            "the same question is not asked twice"
        );
        rig.footers.follow(None);
        assert!(rig.footers.held().is_empty());
    }
}
