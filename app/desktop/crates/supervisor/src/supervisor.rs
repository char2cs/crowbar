mod event;
use event::daemon_event;
use event::supervisor_event;
mod lifecycle;
pub(crate) mod monitoring;
use lifecycle::readiness;
use lifecycle::recovery;
use lifecycle::served_now;
use lifecycle::spawn;
mod supervise;
pub(crate) mod supervision;

pub use daemon_event::DaemonEvent;

use std::path::Path;
use std::sync::Arc;

use tokio::sync::{broadcast, mpsc, oneshot, watch};
use tokio::task::JoinHandle;

use crate::config::Config;
use crate::error::Error;
use crate::leftover::{self, HomeClaim};
use crate::supervisor::supervise::supervise;
use crate::supervisor::supervision::Bus;
use crate::supervisor::supervision::Command;
use crate::supervisor::supervision::Supervision;
use crate::supervisor::supervisor_event::SupervisorEvent;

const COMMAND_QUEUE: usize = 8;

#[derive(Debug)]
pub struct Supervisor {
    commands: mpsc::Sender<Command>,
    bus: Arc<Bus>,
    task: JoinHandle<()>,
}

fn stopped(why: impl std::fmt::Display) -> Error {
    tracing::debug!("the supervisor is no longer running: {why}");
    Error::Stopped
}

impl Supervisor {
    #[must_use]
    pub fn start(config: Config) -> Self {
        Self::supervising(config, None)
    }

    pub async fn take_over(
        config: Config,
        claim: &Path,
    ) -> Self {
        let mut claim = HomeClaim::at(claim);
        if claim.hold() {
            leftover::end(&config).await;
        }
        Self::supervising(config, Some(claim))
    }

    fn supervising(
        config: Config,
        claim: Option<HomeClaim>,
    ) -> Self {
        let bus = Arc::new(Bus::default());
        let (commands, receiver) = mpsc::channel(COMMAND_QUEUE);
        let mut supervision = Supervision::new(config, Arc::clone(&bus));
        supervision.claim = claim;
        let task = tokio::spawn(supervise(supervision, receiver));
        Self {
            commands,
            bus,
            task,
        }
    }

    #[must_use]
    pub fn events(&self) -> broadcast::Receiver<DaemonEvent> {
        self.bus.subscribe()
    }

    #[must_use]
    pub fn current(&self) -> watch::Receiver<DaemonEvent> {
        self.bus.current()
    }

    pub async fn restart(&self) -> Result<(), Error> {
        let (reply, answer) = oneshot::channel();
        self.commands
            .send(Command::Restart(reply))
            .await
            .map_err(stopped)?;
        answer.await.map_err(stopped)?
    }

    pub fn heard_answer(&self) {
        if self.commands.try_send(Command::Answered).is_err() {
            tracing::debug!("the supervisor is busy or stopped; the answer goes unreported");
        }
    }

    pub async fn stop(&self) {
        self.ask_to_stop().await;
        self.commands.closed().await;
    }

    async fn ask_to_stop(&self) {
        let (done, finished) = oneshot::channel();
        if self.commands.send(Command::Stop(done)).await.is_ok() && finished.await.is_err() {
            crate::journal_sink::emit(&SupervisorEvent::StopUnconfirmed);
        }
    }
}

impl Drop for Supervisor {
    fn drop(&mut self) {
        let (done, _unwanted) = oneshot::channel();
        if self.commands.try_send(Command::Stop(done)).is_err() {
            self.task.abort();
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{missing_binary, until_recovering};

    async fn until_stopped(
        events: &mut broadcast::Receiver<DaemonEvent>
    ) -> Result<DaemonEvent, broadcast::error::RecvError> {
        let mut last = events.recv().await;
        while matches!(&last, Ok(event) if *event != DaemonEvent::Stopped) {
            last = events.recv().await;
        }
        last
    }

    #[tokio::test]
    async fn a_restart_while_the_daemon_is_not_up_is_accepted_and_one_after_stop_is_refused() {
        let supervisor = Supervisor::start(missing_binary());
        let mut events = supervisor.events();
        until_recovering(&mut events).await;
        supervisor.restart().await.unwrap();
        let commands = supervisor.commands.clone();
        supervisor.stop().await;
        let (reply, _answer) = oneshot::channel();
        assert!(
            commands.send(Command::Restart(reply)).await.is_err(),
            "supervision has ended"
        );
    }

    #[tokio::test]
    async fn dropping_the_handle_asks_the_task_to_stop_instead_of_leaving_it_running() {
        let supervisor = Supervisor::start(missing_binary());
        let mut events = supervisor.events();
        let commands = supervisor.commands.clone();
        drop(supervisor);
        let last = until_stopped(&mut events).await;
        assert_eq!(
            last,
            Ok(DaemonEvent::Stopped),
            "the stream ended without a Stopped event"
        );
        commands.closed().await;
    }
}
