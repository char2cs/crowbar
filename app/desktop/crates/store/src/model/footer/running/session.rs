use tokio::runtime::Handle;
use tokio::sync::mpsc;
use tokio::task::JoinHandle;

use crate::footer::asking::command::Command;
use crate::footer::asking::opened::Opened;
use crate::footer::asking::question::Question;
use crate::footer::contribution::contributors::Contributors;
use crate::footer::running::runner::Runner;
use crate::model::live::OutcomeSink;

pub(crate) struct Session {
    pub(crate) host: String,
    pub(crate) question: Question,
    commands: mpsc::UnboundedSender<Command>,
    task: JoinHandle<()>,
}

impl Drop for Session {
    fn drop(&mut self) {
        self.task.abort();
    }
}

impl Session {
    pub(crate) fn spawn(
        handle: &Handle,
        opened: Opened,
        sink: OutcomeSink,
    ) -> Self {
        let (commands, inbox) = mpsc::unbounded_channel();
        let Opened {
            pane,
            host,
            client,
            question,
        } = opened;
        let contributors = Contributors::new(question.clone());
        let task = handle.spawn(async move {
            let runner = Runner::new((pane, client), contributors, sink);
            runner.run(inbox).await;
        });
        Self {
            host,
            question,
            commands,
            task,
        }
    }

    pub(crate) fn tell(
        &self,
        command: Command,
    ) {
        if self.commands.send(command).is_err() {
            tracing::debug!(host = %self.host, "the footer session ended before it was told");
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::Client;
    use protocol::HostId;

    use super::*;
    use crate::footer::asking::mode::Mode;
    use crate::model::live::Outcome;
    use crate::test_support::FakeDaemon;

    #[tokio::test(start_paused = true)]
    async fn a_session_tells_its_pane_at_once_and_says_nothing_after_it_is_dropped() {
        let daemon = FakeDaemon::shared();
        daemon.ok(
            "GET",
            "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new",
            "[]",
        );
        let client = Client::new(daemon, HostId::new("local").unwrap());
        let (sender, mut told) = mpsc::unbounded_channel();
        let sink: OutcomeSink = Arc::new(move |outcome| drop(sender.send(outcome)));
        let opened = Opened {
            pane: "p1".to_owned(),
            host: "local".to_owned(),
            client,
            question: Question::new("s1", "f1", Mode::New),
        };
        let session = Session::spawn(&Handle::current(), opened, sink);
        let first = told.recv().await;
        assert!(matches!(first, Some(Outcome::Footer { pane, .. }) if pane == "p1"));
        drop(session);
        assert!(
            told.recv().await.is_none(),
            "the task ended with the session"
        );
    }
}
