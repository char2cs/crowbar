mod adapters;
mod command_line;
mod home_claim;
mod leftover_event;

use std::io;
use std::path::Path;
use std::time::Duration;

use platform::ProcessExit;
use rustix::process::{Pid, Signal, kill_process};
use tokio::net::UnixStream;

pub(crate) use home_claim::HomeClaim;

use crate::boot::config::Config;
use crate::fault::journal_sink::emit;
use crate::boot::leftover::command_line::{command_line, is_orphaned, serves_for_an_app};
use crate::boot::leftover::leftover_event::LeftoverEvent;

pub(crate) async fn end(config: &Config) {
    let socket = &config.paths.socket;
    let Some(pid) = listener_of(socket).await else {
        return;
    };
    let grace = config.timings.sigterm_grace;
    match end_if_ours(pid, socket, grace).await {
        Ok(true) => emit(&LeftoverEvent::Ended { pid }),
        Ok(false) => emit(&LeftoverEvent::Spared { pid }),
        Err(error) => emit(&LeftoverEvent::Unended { pid, error: &error }),
    }
}

async fn listener_of(socket: &Path) -> Option<Pid> {
    let stream = UnixStream::connect(socket).await;
    let credentials = stream.and_then(|stream| stream.peer_cred());
    let pid = credentials
        .inspect_err(|error| tracing::debug!(%error, "no backend is left on the socket"))
        .ok()?
        .pid()?;
    Pid::from_raw(pid).filter(|pid| *pid != rustix::process::getpid())
}

async fn end_if_ours(
    pid: Pid,
    socket: &Path,
    grace: Duration,
) -> io::Result<bool> {
    let exit = ProcessExit::watch(pid)?;
    let command = command_line(pid).await;
    let ours = command.is_some_and(|command| serves_for_an_app(&command, socket));
    if !ours || !is_orphaned(pid).await {
        return Ok(false);
    }
    let ending = tokio::task::spawn_blocking(move || terminate(&exit, pid, grace));
    ending.await.map_err(io::Error::other)?
}

fn terminate(
    exit: &ProcessExit,
    pid: Pid,
    grace: Duration,
) -> io::Result<bool> {
    if exit.within(Duration::ZERO)? {
        return Ok(true);
    }
    kill_process(pid, Signal::TERM)?;
    if exit.within(grace)? {
        return Ok(true);
    }
    kill_process(pid, Signal::KILL)?;
    let killed = exit.within(grace)?;
    killed
        .then_some(true)
        .ok_or_else(|| io::ErrorKind::TimedOut.into())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::missing_binary;

    #[tokio::test]
    async fn a_socket_nobody_serves_names_no_process() {
        let socket = missing_binary().paths.socket;
        assert_eq!(listener_of(&socket).await, None);
    }
}
