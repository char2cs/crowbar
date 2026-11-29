use std::io;
use std::path::{Path, PathBuf};
use std::process::{Child, Command, ExitStatus, Stdio};
use std::time::Duration;

use supervisor::{Config, DaemonEvent, Supervisor, Timings};
use tokio::net::UnixListener;

use crate::support::{fast_timings, within_budget};

pub(crate) struct Leftover(Child);

impl Leftover {
    pub(crate) async fn serving(config: &Config) -> Result<Self, Box<dyn std::error::Error>> {
        let host = format!("unix://{}", config.paths.socket.display());
        Self::started(config, &["serve", "--host", &host]).await
    }

    pub(crate) async fn started(
        config: &Config,
        args: &[&str],
    ) -> Result<Self, Box<dyn std::error::Error>> {
        let up = format!("{}.up", config.paths.socket.display());
        let listening = UnixListener::bind(&up)?;
        let child = Command::new(&config.binary)
            .args(args)
            .stdin(Stdio::null())
            .spawn()?;
        let leftover = Self(child);
        within_budget(listening.accept()).await??;
        std::fs::remove_file(Path::new(&up))?;
        Ok(leftover)
    }

    pub(crate) fn pid(&self) -> u32 {
        self.0.id()
    }

    pub(crate) fn running(&mut self) -> io::Result<bool> {
        Ok(self.0.try_wait()?.is_none())
    }

    pub(crate) fn ended(&mut self) -> io::Result<Option<ExitStatus>> {
        self.0.try_wait()
    }
}

impl Drop for Leftover {
    fn drop(&mut self) {
        if let Err(error) = self.0.kill().and_then(|()| self.0.wait().map(drop)) {
            tracing::debug!("the leftover daemon was already gone: {error}");
        }
    }
}

pub(crate) fn claim_of(config: &Config) -> PathBuf {
    config
        .paths
        .socket
        .with_file_name("shell")
        .join("backend.lock")
}

pub(crate) fn quick() -> Timings {
    Timings {
        sigterm_grace: Duration::from_secs(1),
        ..fast_timings()
    }
}

pub(crate) async fn ready_pid(
    supervisor: &Supervisor
) -> Result<Option<u32>, Box<dyn std::error::Error>> {
    let mut current = supervisor.current();
    let event = within_budget(current.wait_for(|event| {
        matches!(
            event,
            DaemonEvent::Ready { .. } | DaemonEvent::GaveUp { .. }
        )
    }))
    .await??
    .clone();
    match event {
        DaemonEvent::Ready { pid } => Ok(pid),
        other => Err(format!("the backend never served: {other:?}").into()),
    }
}
