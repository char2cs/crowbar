use std::cell::RefCell;
use std::collections::BTreeMap;
use std::sync::Arc;

use gpui::{App, AppContext as _, Entity, Focusable as _, WeakEntity, Window};
use layout::ScrollFacts;
use protocol::PaneId;
use ptysession::{Binding, Connection, Ends, TerminalSessions};

use crate::TerminalView;
use crate::panes::chat_hosts::ChatHosts;
use crate::panes::pruned_session::PrunedSession;
use crate::panes::terminal_ids::TerminalIds;
use crate::panes::terminal_owner::TerminalOwner;
use crate::panes::terminal_request::TerminalRequest;

mod pruning;
mod wiring;

pub type TerminalRequests = Arc<dyn Fn(TerminalRequest) + Send + Sync>;

pub struct TerminalPanes {
    ids: TerminalIds,
    sessions: TerminalSessions,
    hosts: ChatHosts,
    views: RefCell<BTreeMap<PaneId, Entity<TerminalView>>>,
    settings: RefCell<crate::Settings>,
    requests: TerminalRequests,
    pruned: RefCell<Vec<PrunedSession>>,
    borrowed: RefCell<Vec<WeakEntity<TerminalView>>>,
}

impl TerminalPanes {
    pub fn new(
        ids: TerminalIds,
        (sessions, hosts): (TerminalSessions, ChatHosts),
        requests: TerminalRequests,
    ) -> Self {
        Self {
            ids,
            sessions,
            hosts,
            views: RefCell::default(),
            settings: RefCell::default(),
            requests,
            pruned: RefCell::default(),
            borrowed: RefCell::default(),
        }
    }

    pub fn apply(
        &self,
        settings: crate::Settings,
        cx: &mut App,
    ) {
        let own = self.views.borrow();
        let borrowed = self.borrowed.borrow();
        let borrowed = borrowed.iter().filter_map(WeakEntity::upgrade);
        let views: Vec<_> = own.values().cloned().chain(borrowed).collect();
        drop(own);
        for view in views {
            view.update(cx, |view, cx| view.set_settings(settings.clone(), cx));
        }
        *self.settings.borrow_mut() = settings;
    }

    pub fn is_terminal(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.ids.contains(pane)
    }

    pub fn holds_keyboard(
        &self,
        pane: &PaneId,
        window: &Window,
        cx: &App,
    ) -> bool {
        let views = self.views.borrow();
        let view = views.get(pane);
        view.is_some_and(|view| view.focus_handle(cx).is_focused(window))
    }

    pub fn focus(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        if let Some(view) = self.view(pane, cx) {
            window.focus(&view.focus_handle(cx), cx);
        }
    }

    pub fn scroll_facts(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> Option<ScrollFacts> {
        let views = self.views.borrow();
        Some(views.get(pane)?.read(cx).scroll_facts())
    }

    pub fn release(&self) {
        self.end_unshown();
        self.views
            .borrow_mut()
            .retain(|open, _| self.ids.contains(open));
    }

    pub fn view(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> Option<Entity<TerminalView>> {
        if !self.ids.contains(pane) {
            return None;
        }
        let owner = self.ids.owner_of(pane);
        let existing = self.views.borrow().get(pane).cloned();
        Some(existing.unwrap_or_else(|| self.create((pane, owner.as_ref()), cx)))
    }

    fn create(
        &self,
        (pane, owner): (&PaneId, Option<&TerminalOwner>),
        cx: &mut App,
    ) -> Entity<TerminalView> {
        let (view, connection) = self.open(pane, cx);
        self.connect(owner, connection);
        self.views.borrow_mut().insert(pane.clone(), view.clone());
        view
    }

    pub fn borrow_session(
        &self,
        pane: &PaneId,
        (thread, session): (&str, &str),
        cx: &mut App,
    ) -> ptysession::Result<Entity<TerminalView>> {
        let owner = TerminalOwner::thread(thread);
        let base = owner.base()?;
        let (view, connection) = self.open(pane, cx);
        let binding = Binding::Borrowed(session.to_owned());
        self.sessions_of(&owner).open(base, binding, connection);
        let mut borrowed = self.borrowed.borrow_mut();
        borrowed.retain(|view| view.upgrade().is_some());
        borrowed.push(view.downgrade());
        Ok(view)
    }

    fn open(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> (Entity<TerminalView>, Connection) {
        let (link, peer) = crate::Link::open();
        let view = cx.new(|cx| TerminalView::new(link, self.settings.borrow().clone(), cx));
        let (requests, source) = (Arc::clone(&self.requests), pane.clone());
        cx.subscribe(&view, move |_, event: &crate::Event, _| {
            Self::forward(&requests, &source, event);
        })
        .detach();
        let (frames, messages) = peer.into_channels();
        let reports = Self::report_into_shell(Arc::clone(&self.requests), pane.clone(), cx);
        let connection = Connection {
            pane: pane.clone(),
            ends: Ends { frames, messages },
            reports,
        };
        (view, connection)
    }
}

ui::opaque_debug!(TerminalPanes);

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::Layout;
    use panehost::terminal_layout;

    use super::*;
    use crate::panes::idle_terminals::{heard_terminals, idle_terminals};

    fn panes_for(layout: &Layout) -> TerminalPanes {
        let ids = TerminalIds::default();
        ids.follow(layout);
        idle_terminals(ids).unwrap()
    }

    #[gpui::test]
    fn a_terminal_pane_gets_one_view_and_keeps_it(cx: &mut TestAppContext) {
        cx.executor().allow_parking();
        cx.update(|cx| ui::init(cx).unwrap());
        let panes = panes_for(&terminal_layout(Some("c1")).unwrap());
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new("t1").unwrap();
        let first = cx.update(|_, cx| panes.view(&pane, cx));
        let second = cx.update(|_, cx| panes.view(&pane, cx));
        assert_eq!(
            first.map(|view| view.entity_id()),
            second.map(|view| view.entity_id())
        );
        assert!(panes.is_terminal(&pane), "followed from the layout");
    }

    #[gpui::test]
    fn a_focused_terminal_pane_takes_the_keyboard(cx: &mut TestAppContext) {
        cx.executor().allow_parking();
        cx.update(|cx| ui::init(cx).unwrap());
        let panes = panes_for(&terminal_layout(Some("c1")).unwrap());
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new("t1").unwrap();
        cx.update(|window, cx| panes.focus(&pane, window, cx));
        let terminal = cx.update(|_, cx| panes.view(&pane, cx)).unwrap();
        let focused = cx.update(|window, cx| terminal.focus_handle(cx).is_focused(window));
        assert!(focused, "the terminal holds the keyboard");
    }

    #[gpui::test]
    fn a_terminal_beside_a_chat_starts_a_session_of_its_own(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let ids = TerminalIds::default();
        ids.follow(&terminal_layout(Some("c1")).unwrap());
        let (heard, requests) = async_channel::unbounded();
        let (panes, sessions) = heard_terminals(ids, heard).unwrap();
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new("t1").unwrap();
        cx.update(|_, cx| panes.view(&pane, cx));
        let first = sessions.block_on(requests.recv()).unwrap();
        let created = ptysession::SessionPaths::chat("c1").unwrap();
        assert_eq!(
            first,
            format!("POST {}", created.create_path()),
            "the chat's terminal asked for a new shell, not a session already running"
        );
    }

    #[gpui::test]
    fn an_agent_s_terminal_is_borrowed_and_no_new_shell_is_asked_for(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (heard, requests) = async_channel::unbounded();
        let (panes, sessions) = heard_terminals(TerminalIds::default(), heard).unwrap();
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new("agent").unwrap();
        let shown = cx.update(|_, cx| panes.borrow_session(&pane, ("c1", "s7"), cx));
        let first = sessions.block_on(requests.recv()).unwrap();
        assert_eq!(first, "GET /v1/threads/c1/terminals");
        let larger = crate::Settings {
            font_size: 28.0,
            ..crate::Settings::default()
        };
        cx.update(|_, cx| panes.apply(larger, cx));
        let size = shown
            .unwrap()
            .read_with(cx, |view, _| view.settings.font_size);
        assert_eq!(size, 28.0, "it follows the settings like the others");
        let refused = cx.update(|_, cx| panes.borrow_session(&pane, ("../c1", "s7"), cx));
        assert!(refused.is_err(), "a thread's id cannot name another path");
    }

    #[gpui::test]
    fn other_panes_get_no_terminal(cx: &mut TestAppContext) {
        let panes = panes_for(&terminal_layout(None).unwrap());
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let other = PaneId::new("p9").unwrap();
        assert!(cx.update(|_, cx| panes.view(&other, cx)).is_none());
    }

    struct Shown(gpui::AnyView);

    impl gpui::Render for Shown {
        fn render(
            &mut self,
            _window: &mut Window,
            _cx: &mut gpui::Context<'_, Self>,
        ) -> impl gpui::IntoElement {
            self.0.clone()
        }
    }

    #[gpui::test]
    fn a_larger_font_applied_live_shrinks_the_grid(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let panes = panes_for(&terminal_layout(Some("c1")).unwrap());
        let pane = PaneId::new("t1").unwrap();
        let (shown, cx) = cx.add_window_view(|_, cx| Shown(panes.view(&pane, cx).unwrap().into()));
        cx.run_until_parked();
        cx.update(|window, cx| window.draw(cx).clear(cx));
        let terminal = cx.read_entity(&shown, |shown, _| {
            shown.0.clone().downcast::<TerminalView>().unwrap()
        });
        let before = cx.read_entity(&terminal, |view, _| view.grid_size());
        let larger = crate::Settings {
            font_size: 28.0,
            ..crate::Settings::default()
        };
        cx.update(|_, cx| panes.apply(larger, cx));
        cx.run_until_parked();
        cx.update(|window, cx| window.draw(cx).clear(cx));
        let after = cx.read_entity(&terminal, |view, _| view.grid_size());
        assert!(
            after.0 < before.0,
            "{after:?} should have fewer columns than {before:?}"
        );
    }
}
