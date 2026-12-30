use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

use layout::{Layout, PaneInstance};
use panehost::{TERMINAL_SESSION, Titles, terminal_label, terminals_in};
use protocol::{PaneId, PaneTitle};

use crate::panes::terminal_owner::TerminalOwner;

type Chats = BTreeMap<PaneId, Option<TerminalOwner>>;
type Labels = BTreeMap<PaneId, String>;
type Left = Vec<(PaneId, (TerminalOwner, String))>;

#[derive(Debug, Clone, Default)]
pub struct TerminalIds {
    panes: Rc<RefCell<Chats>>,
    labels: Rc<RefCell<Labels>>,
    sessions: Rc<RefCell<Labels>>,
    left: Rc<RefCell<Left>>,
}

impl TerminalIds {
    pub(super) fn contains(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.panes.borrow().contains_key(pane)
    }

    pub fn owner_of(
        &self,
        pane: &PaneId,
    ) -> Option<TerminalOwner> {
        self.panes.borrow().get(pane).cloned().flatten()
    }

    pub fn saved_session(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        self.sessions.borrow().get(pane).cloned()
    }

    pub fn follow(
        &self,
        layout: &Layout,
    ) {
        let terminals = terminals_in(layout);
        self.note_left(&terminals);
        let chats = terminals
            .iter()
            .map(|(pane, instance)| (pane.clone(), TerminalOwner::of(&instance.params)));
        let labels = terminals
            .iter()
            .map(|(pane, instance)| (pane.clone(), terminal_label(instance)));
        let sessions = terminals.iter().filter_map(|(pane, instance)| {
            let saved = instance.state.as_value().get(TERMINAL_SESSION)?.as_str()?;
            Some((pane.clone(), saved.to_owned()))
        });
        *self.panes.borrow_mut() = chats.collect();
        *self.labels.borrow_mut() = labels.collect();
        *self.sessions.borrow_mut() = sessions.collect();
    }

    pub(super) fn take_left(&self) -> Left {
        self.left.take()
    }

    fn note_left(
        &self,
        staying: &[(PaneId, &PaneInstance)],
    ) {
        let (sessions, owners) = (self.sessions.borrow(), self.panes.borrow());
        let gone = sessions
            .iter()
            .filter(|(pane, _)| staying.iter().all(|(open, _)| open != *pane));
        let left = gone.filter_map(|(pane, session)| {
            let owner = owners.get(pane)?.clone()?;
            Some((pane.clone(), (owner, session.clone())))
        });
        self.left.borrow_mut().extend(left);
    }

    pub fn name_into(
        &self,
        titles: &Titles,
    ) {
        let labels = self.labels.borrow();
        let untitled = labels.iter().filter(|(pane, _)| titles.get(pane).is_none());
        for (pane, label) in untitled {
            name(titles, pane, label);
        }
    }
}

fn name(
    titles: &Titles,
    pane: &PaneId,
    label: &str,
) {
    if let Ok(title) = PaneTitle::new(label) {
        titles.set(pane.clone(), title);
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, TERMINAL, TabId};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    fn ensure_tab(
        layout: &mut Layout,
        tab: TabId,
    ) {
        if !layout.tabs().is_empty() {
            return;
        }
        let add = Command::AddTab {
            id: tab,
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        panehost::host_chat(layout, tab, None).unwrap();
    }

    fn open(
        layout: &mut Layout,
        (pane, type_id): (&str, &str),
        params: Params,
    ) {
        let instance = PaneInstance {
            pane_id: PaneId::new(pane).unwrap(),
            type_id: PaneTypeId::new(type_id).unwrap(),
            params,
            state: PaneState::default(),
        };
        let tab = TabId(1);
        ensure_tab(layout, tab);
        let placement = None;
        let command = Command::OpenPane {
            tab,
            instance,
            placement,
        };
        layout.apply(command).unwrap();
    }

    #[test]
    fn terminal_panes_are_followed_with_their_chat() {
        let mut layout = Layout::default();
        let chat = Params::default().with("threadId", "c1").unwrap();
        open(&mut layout, ("t1", TERMINAL), chat);
        open(&mut layout, ("t2", TERMINAL), Params::default());
        open(&mut layout, ("p3", "core.chat"), Params::default());
        let ids = TerminalIds::default();
        ids.follow(&layout);
        let (t1, t2) = (PaneId::new("t1").unwrap(), PaneId::new("t2").unwrap());
        let owner = ids.owner_of(&t1);
        let chat = owner.as_ref().map(TerminalOwner::chat);
        assert_eq!(chat, Some("c1"), "with chat");
        assert_eq!(ids.owner_of(&t2), None, "without chat");
        assert!(ids.contains(&t2), "still a terminal");
        assert!(
            !ids.contains(&PaneId::new("p3").unwrap()),
            "a chat is no terminal"
        );
    }

    #[test]
    fn a_closed_terminal_is_forgotten() {
        let mut layout = Layout::default();
        open(&mut layout, ("t1", TERMINAL), Params::default());
        let ids = TerminalIds::default();
        ids.follow(&layout);
        layout
            .apply(Command::ClosePane {
                pane: PaneId::new("t1").unwrap(),
            })
            .unwrap();
        ids.follow(&layout);
        assert!(!ids.contains(&PaneId::new("t1").unwrap()));
    }

    #[test]
    fn a_terminal_remembers_the_session_it_was_bound_to() {
        let mut layout = Layout::default();
        open_with_state(&mut layout, serde_json::json!({ "sessionId": "s7" }));
        let ids = TerminalIds::default();
        ids.follow(&layout);
        let pane = PaneId::new("t1").unwrap();
        assert_eq!(ids.saved_session(&pane).as_deref(), Some("s7"));
    }

    type LabelCase = (&'static str, Option<&'static str>, &'static str);

    const CASES: [LabelCase; 4] = [
        ("a folder", Some("/work/src"), "src"),
        ("a trailing slash", Some("docs/"), "docs"),
        ("the root", Some("/"), "Terminal"),
        ("no folder", None, "Terminal"),
    ];

    fn open_in(
        layout: &mut Layout,
        directory: Option<&str>,
    ) {
        let state = directory.map_or_else(PaneState::default, |dir| {
            PaneState::new(serde_json::json!({ "directory": dir })).unwrap()
        });
        open_pane_with(layout, state);
    }

    fn open_with_state(
        layout: &mut Layout,
        state: serde_json::Value,
    ) {
        open_pane_with(layout, PaneState::new(state).unwrap());
    }

    fn open_pane_with(
        layout: &mut Layout,
        state: PaneState,
    ) {
        let instance = PaneInstance {
            pane_id: PaneId::new("t1").unwrap(),
            type_id: PaneTypeId::new(TERMINAL).unwrap(),
            params: Params::default(),
            state,
        };
        let tab = TabId(1);
        ensure_tab(layout, tab);
        let placement = None;
        layout
            .apply(Command::OpenPane {
                tab,
                instance,
                placement,
            })
            .unwrap();
    }

    #[test]
    fn terminals_are_titled_by_their_folder() {
        for (name, directory, expected) in CASES {
            let mut layout = Layout::default();
            open_in(&mut layout, directory);
            let (ids, titles) = (TerminalIds::default(), Titles::default());
            ids.follow(&layout);
            ids.name_into(&titles);
            let pane = PaneId::new("t1").unwrap();
            assert_eq!(
                titles.get(&pane).map(|t| t.to_string()),
                Some(expected.into()),
                "{name}"
            );
        }
    }

    #[test]
    fn a_name_the_user_gave_wins_over_the_folder() {
        let mut layout = Layout::default();
        open_with_state(
            &mut layout,
            serde_json::json!({"directory": "/w/src", "title": "logs"}),
        );
        let (ids, titles) = (TerminalIds::default(), Titles::default());
        ids.follow(&layout);
        ids.name_into(&titles);
        let pane = PaneId::new("t1").unwrap();
        assert_eq!(
            titles.get(&pane).map(|t| t.to_string()),
            Some("logs".into())
        );
    }

    #[test]
    fn a_title_the_terminal_already_has_is_kept() {
        let mut layout = Layout::default();
        open_in(&mut layout, Some("/work/src"));
        let (ids, titles) = (TerminalIds::default(), Titles::default());
        let pane = PaneId::new("t1").unwrap();
        titles.set(pane.clone(), PaneTitle::new("vim").unwrap());
        ids.follow(&layout);
        ids.name_into(&titles);
        assert_eq!(titles.get(&pane).map(|t| t.to_string()), Some("vim".into()));
    }
}
