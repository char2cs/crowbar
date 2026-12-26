use std::sync::Arc;

use super::answer_event::AnswerEvent;

use crate::daemon::daemon_link::DaemonLink;
use crate::daemon::daemon_link::boot::launch::try_launch;
use crate::daemon::daemon_link::state::link_state::LinkState;
use crate::shell::inbox::signal::logged;
use crate::system::app_options::AppOptions;

impl DaemonLink {
    pub(crate) fn shutdown(&self) {
        let _launches_done = self.runtime.block_on(self.state.turn());
        if let Some(supervisor) = self.state.take_supervisor() {
            self.runtime.block_on(supervisor.stop());
        }
    }

    pub(crate) fn restart(&self) -> async_channel::Receiver<Result<(), supervisor::Error>> {
        let (answer, answered) = async_channel::bounded(1);
        let Some(supervisor) = self.state.supervisor() else {
            self.relaunch();
            relaunched(&answer);
            return answered;
        };
        self.runtime.spawn(answer_restart(supervisor, answer));
        answered
    }

    fn relaunch(&self) {
        let options = self.options.clone();
        let state = Arc::clone(&self.state);
        let sender = self.sender.clone();
        self.runtime
            .spawn(async move { relaunch_unless_running(&options, &state, &sender).await });
    }
}

fn relaunched(answer: &async_channel::Sender<Result<(), supervisor::Error>>) {
    if answer.try_send(Ok(())).is_err() {
        logged::emit(&AnswerEvent::RelaunchUnheard);
    }
}

async fn answer_restart(
    supervisor: Arc<supervisor::Supervisor>,
    answer: async_channel::Sender<Result<(), supervisor::Error>>,
) {
    if answer.send(supervisor.restart().await).await.is_err() {
        logged::emit(&AnswerEvent::RestartUnheard);
    }
}

async fn relaunch_unless_running(
    options: &AppOptions,
    state: &LinkState,
    sender: &async_channel::Sender<startup::Input>,
) {
    let _turn = state.turn().await;
    if state.supervisor().is_none() {
        try_launch(options, state, sender).await;
    }
}

#[cfg(test)]
mod tests {
    use supervisor::{DaemonEvent, DaemonPaths, Supervisor};
    use tokio::sync::broadcast::Receiver;

    use super::*;
    use crate::daemon::daemon_link::state::link_state::linked;
    use crate::system::test_support::{link_without_daemon, options_without_a_daemon};

    fn supervised(link: &DaemonLink) -> (Arc<Supervisor>, Receiver<DaemonEvent>) {
        let paths = DaemonPaths {
            home: "/nonexistent".into(),
            socket: "/nonexistent/daemon.sock".into(),
            log: "/nonexistent/daemon.log".into(),
        };
        let binary = "/nonexistent/daemon".into();
        let config = supervisor::Config::new(binary, paths.clone(), None, "0.0.0");
        let started = link.runtime.block_on(async { Supervisor::start(config) });
        let supervisor = Arc::new(started);
        let events = supervisor.events();
        link.state.adopt(Arc::clone(&supervisor), paths);
        (supervisor, events)
    }

    fn stopped(events: &mut Receiver<DaemonEvent>) -> bool {
        std::iter::from_fn(|| events.try_recv().ok()).any(|event| event == DaemonEvent::Stopped)
    }

    #[test]
    fn quitting_stops_the_backend_even_while_a_restart_holds_it() {
        let link = link_without_daemon();
        let (_restarting, mut events) = supervised(&link);
        link.shutdown();
        assert!(stopped(&mut events));
    }

    #[test]
    fn quitting_during_a_launch_stops_what_the_launch_started() {
        let link = link_without_daemon();
        let launching = link.runtime.block_on(link.state.turn());
        std::thread::scope(|scope| {
            let quit = scope.spawn(|| link.shutdown());
            let (_supervisor, mut events) = supervised(&link);
            drop(launching);
            quit.join().unwrap();
            assert!(stopped(&mut events));
        });
    }

    const ATTEMPTS: &[(&str, usize)] = &[
        ("Retry after a failed launch makes a fresh attempt", 1),
        ("every Retry reports its own failed attempt", 2),
    ];

    fn retry(
        runtime: &tokio::runtime::Runtime,
        state: &LinkState,
        sender: &async_channel::Sender<startup::Input>,
    ) {
        let options = options_without_a_daemon();
        runtime.block_on(relaunch_unless_running(&options, state, sender));
    }

    #[test]
    fn every_retry_without_a_daemon_reports_its_own_halt() {
        let runtime = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()
            .unwrap();
        for (name, attempts) in ATTEMPTS {
            let (state, _locator) = linked();
            let (sender, phases) = async_channel::unbounded();
            (0..*attempts).for_each(|_| retry(&runtime, &state, &sender));
            assert_eq!(phases.len(), *attempts, "{name}");
        }
    }
}
