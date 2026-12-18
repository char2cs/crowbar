use layout::PaneInstance;
use protocol::HostId;

use crate::panes::surface::terminals::session::pruned_session::PrunedSession;
use crate::panes::surface::terminals::session::terminal_panes::TerminalPanes;

impl TerminalPanes {
    pub(crate) fn end_once_hosted(
        &self,
        dropped: &[PaneInstance],
    ) {
        let left = dropped.iter().filter_map(PrunedSession::of);
        self.pruned.borrow_mut().extend(left);
    }

    pub(super) fn end_unshown(&self) {
        let views = self.views.borrow();
        let left = self.ids.take_left().into_iter();
        let unshown = left.filter(|(pane, _)| !views.contains_key(pane));
        let left = unshown.map(|(_, (owner, session))| PrunedSession::Chat { owner, session });
        self.pruned.borrow_mut().extend(left);
        self.data_changed();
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

    use gpui::{TestAppContext, VisualTestContext};
    use layout::{Command, Layout, PaneInstance, TabId};
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use crate::panes::surface::kinds::core::core_panes::TERMINAL;
    use crate::panes::surface::terminals::session::chat_hosts::ChatHosts;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::{host_chat, hosted_terminals};

    const ENDED: [&str; 2] = [
        "DELETE /v1/threads/c1/terminals/s1",
        "DELETE /v1/spaces/p1/terminals/s2",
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

    #[derive(Debug, Clone, Copy, PartialEq)]
    enum Seen {
        Never,
        Shown,
    }

    const CLOSED: [(Seen, &[&str]); 2] = [
        (Seen::Never, &["DELETE /v1/threads/c1/terminals/s1"]),
        (Seen::Shown, &[]),
    ];

    fn restored_terminal() -> Layout {
        let mut layout = Layout::default();
        let (tab, space) = (TabId(1), layout::SpaceId::default());
        let title = String::new();
        layout
            .apply(Command::AddTab {
                id: tab,
                title,
                space,
            })
            .unwrap();
        host_chat(&mut layout, tab, Some("c1"));
        let open = Command::OpenPane {
            tab,
            instance: terminal(("threadId", "c1"), "s1"),
            placement: None,
        };
        layout.apply(open).unwrap();
        layout
    }

    fn heard_after_closing(
        seen: Seen,
        cx: &mut VisualTestContext,
    ) -> Vec<String> {
        let (loaded, hosts) = hosts_not_loaded_yet();
        loaded.set(true);
        let ids = TerminalIds::default();
        ids.follow(&restored_terminal());
        let (heard, requests) = async_channel::unbounded();
        let (panes, runtime) = hosted_terminals(ids.clone(), (heard, hosts));
        let pane = PaneId::new("s1").unwrap();
        cx.update(|window, cx| (seen == Seen::Shown).then(|| panes.view(&pane, window, cx)));
        ids.follow(&Layout::default());
        cx.update(|_, _| {
            panes.release();
            panes.release();
        });
        cx.run_until_parked();
        drop(panes);
        std::iter::from_fn(|| runtime.block_on(requests.recv()).ok()).collect()
    }

    #[gpui::test]
    fn closing_a_terminal_that_was_never_shown_ends_its_session(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        for (seen, expected) in CLOSED {
            assert_eq!(heard_after_closing(seen, cx), expected, "{seen:?}");
        }
    }
}
