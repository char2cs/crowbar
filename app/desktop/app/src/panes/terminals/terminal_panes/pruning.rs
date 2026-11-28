use layout::PaneInstance;
use protocol::HostId;

use super::TerminalPanes;
use crate::panes::terminals::pruned_session::PrunedSession;

impl TerminalPanes {
    pub(crate) fn end_once_hosted(
        &self,
        dropped: &[PaneInstance],
    ) {
        let left = dropped.iter().filter_map(PrunedSession::of);
        self.pruned.borrow_mut().extend(left);
    }

    pub(crate) fn data_changed(&self) {
        self.pruned.borrow_mut().retain(|left| !self.ended(left));
    }

    fn ended(
        &self,
        left: &PrunedSession,
    ) -> bool {
        let host = left
            .host(&self.hosts)
            .and_then(|host| HostId::new(host).ok());
        let Some(host) = host else {
            return false;
        };
        if let Ok(paths) = left.paths() {
            let session = left.session().to_owned();
            drop(self.sessions.on(host).end(paths, session));
        }
        true
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use layout::PaneInstance;
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use crate::panes::kinds::core_panes::TERMINAL;
    use crate::panes::terminals::chat_hosts::ChatHosts;
    use crate::panes::terminals::terminal_ids::TerminalIds;
    use crate::test_support::hosted_terminals;

    const ENDED: [&str; 2] = [
        "DELETE /v0/chats/c1/terminals/s1",
        "DELETE /v0/projects/p1/home/terminals/s2",
    ];

    fn terminal(
        (key, owner): (&str, &str),
        session: &str,
    ) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(session).unwrap(),
            type_id: PaneTypeId::new(TERMINAL).unwrap(),
            params: Params::default().with(key, owner).unwrap(),
            state: PaneState::new(serde_json::json!({ "sessionId": session })).unwrap(),
        }
    }

    fn hosts_not_loaded_yet() -> (Rc<Cell<bool>>, ChatHosts) {
        let loaded = Rc::new(Cell::new(false));
        let (chats, projects) = (Rc::clone(&loaded), Rc::clone(&loaded));
        let hosts = ChatHosts::new(
            Rc::new(move |_| chats.get().then(|| "local".to_owned())),
            Rc::new(move |_| projects.get().then(|| "local".to_owned())),
        );
        (loaded, hosts)
    }

    #[test]
    fn the_sessions_of_panes_dropped_on_load_are_ended_once_their_host_is_known() {
        let (loaded, hosts) = hosts_not_loaded_yet();
        let (heard, requests) = async_channel::unbounded();
        let (panes, runtime) = hosted_terminals(TerminalIds::default(), (heard, hosts));
        panes.end_once_hosted(&[
            terminal(("threadId", "c1"), "s1"),
            terminal(("projectId", "p1"), "s2"),
        ]);
        panes.data_changed();
        loaded.set(true);
        panes.data_changed();
        panes.data_changed();
        drop(panes);
        let ended: Vec<String> =
            std::iter::from_fn(|| runtime.block_on(requests.recv()).ok()).collect();
        assert_eq!(
            ended, ENDED,
            "once each, and only after their host was known"
        );
    }
}
