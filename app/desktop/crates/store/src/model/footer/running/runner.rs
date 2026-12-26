use std::pin::Pin;

use daemonapi::Client;
use tokio::sync::mpsc;
use tokio::time::Sleep;

use crate::footer::asking::command::Command;
use crate::footer::contribution::contributors::Contributors;
use crate::footer::running::hard_stop::hard_stop;
use crate::model::live::{Outcome, OutcomeSink};

pub(crate) struct Runner {
    pane: String,
    client: Client,
    contributors: Contributors,
    sink: OutcomeSink,
    stop: Pin<Box<Sleep>>,
    armed: bool,
}

impl Runner {
    pub(crate) fn new(
        (pane, client): (String, Client),
        contributors: Contributors,
        sink: OutcomeSink,
    ) -> Self {
        Self {
            pane,
            client,
            contributors,
            sink,
            stop: Box::pin(hard_stop()),
            armed: true,
        }
    }

    pub(crate) async fn run(
        mut self,
        mut inbox: mpsc::UnboundedReceiver<Command>,
    ) {
        self.refresh().await;
        self.tell();
        while self.step(&mut inbox).await {}
    }

    async fn step(
        &mut self,
        inbox: &mut mpsc::UnboundedReceiver<Command>,
    ) -> bool {
        let stop = &mut self.stop;
        tokio::select! {
            command = inbox.recv() => self.obey(command).await,
            () = stop, if self.armed => self.expire(),
        }
    }

    async fn obey(
        &mut self,
        command: Option<Command>,
    ) -> bool {
        match command {
            None => return false,
            Some(Command::Heard) => self.refresh().await,
            Some(Command::Retry) => self.retry().await,
            Some(Command::Resend) => {},
        }
        self.tell();
        true
    }

    fn expire(&mut self) -> bool {
        self.contributors.expire();
        self.armed = false;
        self.tell();
        true
    }

    async fn refresh(&mut self) {
        if let Err(error) = self.contributors.refresh(&self.client).await {
            tracing::warn!(%error, "the new-thread footer could not be asked");
        }
    }

    async fn retry(&mut self) {
        self.stop = Box::pin(hard_stop());
        self.armed = true;
        if let Err(error) = self.contributors.retry(&self.client).await {
            tracing::warn!(%error, "the new-thread footer could not be asked again");
        }
    }

    fn tell(&self) {
        (self.sink)(Outcome::Footer {
            pane: self.pane.clone(),
            space: self.contributors.question().space().to_owned(),
            contributors: self.contributors.list().to_vec(),
        });
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;

    use super::*;
    use crate::footer::asking::mode::Mode;
    use crate::footer::asking::question::Question;
    use crate::footer::contribution::contributor_state::ContributorState;
    use crate::footer::running::hard_stop::HARD_STOP;
    use crate::test_support::FakeDaemon;

    const PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new";
    const SLOW: &str = r#"[{"extension":"git","status":"pending"},{"extension":"wf","status":"ready","footer":{"fields":[],"submit":"wf.go"}}]"#;

    struct Rig {
        daemon: Arc<FakeDaemon>,
        commands: mpsc::UnboundedSender<Command>,
        told: mpsc::UnboundedReceiver<Outcome>,
    }

    fn rig() -> Rig {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", PATH, SLOW);
        let client = Client::new(Arc::clone(&daemon) as _, HostId::new("local").unwrap());
        let (sender, told) = mpsc::unbounded_channel();
        let sink: OutcomeSink = Arc::new(move |outcome| drop(sender.send(outcome)));
        let contributors = Contributors::new(Question::new("s1", "f1", Mode::New));
        let runner = Runner::new(("p1".to_owned(), client), contributors, sink);
        let (commands, inbox) = mpsc::unbounded_channel();
        tokio::spawn(runner.run(inbox));
        Rig {
            daemon,
            commands,
            told,
        }
    }

    fn named(state: &ContributorState) -> &'static str {
        match state {
            ContributorState::Waiting => "waiting",
            ContributorState::Ready(_) => "ready",
            ContributorState::DidNotAnswer => "did not answer",
        }
    }

    async fn states(rig: &mut Rig) -> Vec<(String, &'static str)> {
        let Some(Outcome::Footer { contributors, .. }) = rig.told.recv().await else {
            panic!("no footer outcome");
        };
        let named = |contributor: &crate::footer::Contributor| {
            (contributor.extension.clone(), named(&contributor.state))
        };
        contributors.iter().map(named).collect()
    }

    fn row(
        extension: &str,
        state: &'static str,
    ) -> (String, &'static str) {
        (extension.to_owned(), state)
    }

    #[tokio::test(start_paused = true)]
    async fn a_silent_contributor_did_not_answer_two_seconds_after_the_modal_opened() {
        let mut rig = rig();
        let first = states(&mut rig).await;
        assert_eq!(first, [row("git", "waiting"), row("wf", "ready")]);
        let started = tokio::time::Instant::now();
        let stopped = states(&mut rig).await;
        assert_eq!(stopped, [row("git", "did not answer"), row("wf", "ready")]);
        assert_eq!(started.elapsed(), HARD_STOP);
    }

    #[tokio::test(start_paused = true)]
    async fn resend_tells_again_and_retry_asks_again_and_waits_two_more_seconds() {
        let mut rig = rig();
        let first = states(&mut rig).await;
        rig.commands.send(Command::Resend).unwrap();
        assert_eq!(states(&mut rig).await, first);
        assert_eq!(rig.daemon.seen().len(), 1, "resend asks nothing");
        let stopped = states(&mut rig).await;
        assert_eq!(stopped[0], row("git", "did not answer"));
        rig.commands.send(Command::Retry).unwrap();
        assert_eq!(states(&mut rig).await, first);
        assert_eq!(rig.daemon.seen().len(), 2);
        let again = states(&mut rig).await;
        assert_eq!(again[0], row("git", "did not answer"));
    }
}
