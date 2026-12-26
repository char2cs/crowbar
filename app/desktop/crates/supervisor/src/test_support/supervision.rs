use std::path::PathBuf;
use std::sync::Arc;
use std::time::Duration;

use tokio::sync::broadcast;

use crate::boot::config::Config;
use crate::boot::config::DaemonPaths;
use crate::supervisor::DaemonEvent;
use crate::supervisor::daemon::Supervision;
use crate::supervisor::daemon::adapters::system_clock::system_clock;
use crate::supervisor::daemon::exchange::bus::Bus;
use crate::supervisor::daemon::restart_state::restart_budget::RestartBudget;

pub(crate) fn supervision() -> Supervision {
    let paths = DaemonPaths {
        home: "/nonexistent".into(),
        socket: "/nonexistent/d.sock".into(),
        log: "/nonexistent/daemon.log".into(),
    };
    let config = Config::new("crowbar-api".into(), paths, None, "test");
    let budget = RestartBudget::new(config.timings.restart_max, config.timings.restart_window);
    Supervision {
        config,
        bus: Arc::new(Bus::default()),
        log: None,
        budget,
        clock: system_clock(),
        launches: 0,
        claim: None,
    }
}

pub(crate) fn missing_binary() -> Config {
    let paths = DaemonPaths {
        home: PathBuf::from("/crowbar-test-missing"),
        socket: PathBuf::from("/crowbar-test-missing/d.sock"),
        log: PathBuf::from("/crowbar-test-missing/d.log"),
    };
    let binary = PathBuf::from("/definitely/not/crowbar-api");
    let mut config = Config::new(binary, paths, None, "test");
    config.timings.respawn_base = Duration::from_millis(1);
    config
}

pub(crate) async fn until_recovering(events: &mut broadcast::Receiver<DaemonEvent>) {
    while !matches!(events.recv().await, Ok(DaemonEvent::Recovering { .. })) {}
}
