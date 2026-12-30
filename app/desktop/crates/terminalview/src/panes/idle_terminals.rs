use std::io::{Error, Result};
use std::rc::Rc;
use std::sync::Arc;

use daemonapi::NoDaemon;
use protocol::HostId;
use ptysession::TerminalSessions;
use tokio::runtime::{Builder, Runtime};

use crate::panes::chat_hosts::ChatHosts;
use crate::panes::terminal_ids::TerminalIds;
use crate::panes::terminal_panes::{TerminalPanes, TerminalRequests};
use crate::panes::terminal_request::TerminalRequest;

pub fn idle_terminals(ids: TerminalIds) -> Result<TerminalPanes> {
    idle_terminals_into(ids, unheard())
}

pub fn idle_terminals_into(
    ids: TerminalIds,
    requests: TerminalRequests,
) -> Result<TerminalPanes> {
    let sessions = idle_sessions()?;
    Ok(TerminalPanes::new(ids, (sessions, no_chats()), requests))
}

pub fn heard_terminals(
    ids: TerminalIds,
    heard: async_channel::Sender<String>,
) -> Result<(TerminalPanes, Runtime)> {
    hosted_terminals(ids, (heard, no_chats()))
}

pub fn hosted_terminals(
    ids: TerminalIds,
    (heard, hosts): (async_channel::Sender<String>, ChatHosts),
) -> Result<(TerminalPanes, Runtime)> {
    let (sessions, runtime) = telling_sessions(heard)?;
    let panes = TerminalPanes::new(ids, (sessions, hosts), unheard());
    Ok((panes, runtime))
}

pub fn telling_sessions(
    heard: async_channel::Sender<String>
) -> Result<(TerminalSessions, Runtime)> {
    let runtime = current_thread()?;
    let sessions = sessions_on(NoDaemon::telling(heard), &runtime)?;
    Ok((sessions, runtime))
}

fn no_chats() -> ChatHosts {
    ChatHosts::new(Rc::new(|_| None), Rc::new(|_| None))
}

fn idle_sessions() -> Result<TerminalSessions> {
    sessions_on(NoDaemon::timing_out(), &current_thread()?)
}

fn current_thread() -> Result<Runtime> {
    Builder::new_current_thread().enable_all().build()
}

fn sessions_on(
    daemon: NoDaemon,
    runtime: &Runtime,
) -> Result<TerminalSessions> {
    let host = HostId::new("local").map_err(Error::other)?;
    Ok(TerminalSessions::new(
        Arc::new(daemon),
        host,
        runtime.handle().clone(),
        "crowbar://local",
    ))
}

pub fn heard_by(queue: async_channel::Sender<TerminalRequest>) -> TerminalRequests {
    Arc::new(move |request| queue.try_send(request).unwrap_or_default())
}

fn unheard() -> TerminalRequests {
    Arc::new(|_| {})
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    #[test]
    fn idle_terminals_own_nothing_and_what_is_asked_is_heard() {
        let panes = idle_terminals(TerminalIds::default()).unwrap();
        let pane = PaneId::new("t1").unwrap();
        assert!(!panes.is_terminal(&pane));
        let (queue, asked) = async_channel::unbounded();
        let event = crate::Event::Bell;
        heard_by(queue)(TerminalRequest::Event { pane, event });
        assert!(asked.try_recv().is_ok());
    }
}
