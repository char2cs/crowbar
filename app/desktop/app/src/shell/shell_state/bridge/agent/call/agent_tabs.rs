use std::sync::Arc;

use anyhow::Context as _;
use browser::{AgentAnswer, PageUrl};
use browseragent::{AgentOp, PeerSession, TabCommands, TabSummary};
use layout::Command;
use panehost::Keyboard;
use protocol::PaneId;
use serde_json::{Value, json};

use crate::panes::strip::tracking::focus::focused_chat::chat_pane;
use crate::panes::surface::browser::browser_tabs::{address_of, browser_tabs, chat_browser};
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::shell::shell_state::ShellState;

const TAB_CLOSED: &str = "the tab was closed before the page loaded";

impl ShellState {
    pub(crate) fn browser_tabs(&self) -> Vec<TabSummary> {
        browser_tabs(self.history.layout(), &self.pages)
    }

    pub(crate) fn page_address(
        &self,
        pane: &PaneId,
    ) -> String {
        address_of(self.history.layout(), &self.pages, pane)
    }

    pub(crate) fn page_shown(
        &self,
        pane: &PaneId,
    ) -> Value {
        let state = self.pages.get(pane);
        json!({
            "url": state.map(browser::PageState::url),
            "title": state.and_then(|state| state.title()).unwrap_or_default(),
            "loading": false,
        })
    }

    pub(super) fn tab_to_reuse(
        &self,
        chat: &str,
        op: &AgentOp,
    ) -> Option<PaneId> {
        let AgentOp::Open {
            url,
            new_tab: false,
        } = op
        else {
            return None;
        };
        let open = chat_browser(self.history.layout(), chat)?;
        let in_a_page = self.keyboard.held() == Keyboard::Pane;
        let typed_in = in_a_page && self.focused_pane().as_ref() == Some(&open);
        (url.is_none() || !typed_in).then_some(open)
    }

    pub(super) fn open_agent_browser(
        &mut self,
        chat: &str,
        url: Option<&PageUrl>,
    ) -> anyhow::Result<PaneId> {
        let id = self.serials.next_browser();
        let spec = PaneSpec::agent_browser(&id, chat, url.map(PageUrl::as_str))
            .with_context(|| format!("the browser pane {id} could not be described"))?;
        let host = chat_pane(self.history.layout(), chat)
            .with_context(|| format!("chat {chat} is not open to hold the browser"))?;
        let opened = PaneId::new(&id).with_context(|| format!("{id} is not a pane id"))?;
        let instance = spec.instance(opened.clone());
        self.run(vec![Command::OpenPaneBehind {
            instance,
            onto: host,
        }]);
        self.history
            .layout()
            .pane(&opened)
            .map(|_| opened)
            .with_context(|| format!("the layout did not take pane {id}"))
    }

    pub(crate) fn close_pane(
        &mut self,
        pane: PaneId,
    ) {
        self.apply_unasked(vec![Command::ClosePane { pane }]);
    }

    fn fail_requests_of_closed_panes(&mut self) {
        let layout = self.history.layout();
        let is_open = |pane: &str| PaneId::new(pane).is_ok_and(|id| layout.pane(&id).is_some());
        self.replies.abandon_loads(is_open, TAB_CLOSED);
        let abandoned = self
            .pending_loads
            .take_closed(|pane| layout.pane(pane).is_some());
        for command in abandoned {
            let delivery = self
                .replies
                .complete(&command.id, AgentAnswer::Failed(TAB_CLOSED.into()));
            tracing::debug!(?delivery, id = %command.id, "a request waited for a pane that closed");
        }
    }

    pub(crate) fn open_peer_session(
        &mut self,
        commands: Arc<dyn TabCommands>,
    ) -> PeerSession {
        self.publish_tabs();
        PeerSession {
            tabs: self.tabs_out.subscribe(),
            commands,
            replies: Arc::clone(&self.replies),
        }
    }

    pub(crate) fn publish_tabs(&mut self) {
        self.pages.retain_open(self.history.layout());
        self.fail_requests_of_closed_panes();
        let tabs = self.browser_tabs();
        self.tabs_out
            .send_if_modified(|current| replace_if_changed(current, tabs));
    }
}

fn replace_if_changed(
    current: &mut Vec<TabSummary>,
    tabs: Vec<TabSummary>,
) -> bool {
    if *current == tabs {
        return false;
    }
    *current = tabs;
    true
}

#[cfg(test)]
mod tests {
    use browseragent::{AgentCommand, TabCommands};

    use super::*;
    use crate::system::test_support::{open_chat, open_chat_beside, shell_rig};

    #[derive(Debug)]
    struct Nobody;

    impl TabCommands for Nobody {
        fn run(
            &self,
            _: AgentCommand,
        ) {
        }
    }

    #[test]
    fn a_browser_cannot_open_in_a_chat_that_is_not_open_and_the_reason_is_kept() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "c1");
        let cases = ["c9", "c8"];
        for chat in cases {
            let error = rig.shell.open_agent_browser(chat, None).unwrap_err();
            let reason = format!("chat {chat} is not open to hold the browser");
            assert_eq!(format!("{error:#}"), reason);
        }
    }

    #[test]
    fn an_agent_browser_opens_in_its_own_chat_when_another_is_focused() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "c1");
        let first = rig.shell.layout().tabs()[0].pane_ids()[0].clone();
        open_chat_beside(&mut rig.shell, "c2");
        let browser = rig.shell.open_agent_browser("c1", None).unwrap();
        let group = rig.shell.layout().tabs()[0].group_of(&browser);
        assert_eq!(group.and_then(layout::PaneGroup::chat), Some(&first));
    }

    fn what_the_user_sees(shell: &ShellState) -> (Option<layout::TabId>, Vec<Option<PaneId>>) {
        let shown = shell.showing().map(layout::Tab::id);
        let tabs = shell.layout().tabs().iter();
        let per_tab = tabs.flat_map(|tab| {
            let focused = tab.focused().cloned();
            let group = focused.as_ref().and_then(|pane| tab.group_of(pane));
            [
                focused.clone(),
                group.and_then(layout::PaneGroup::shown).cloned(),
            ]
        });
        (shown, per_tab.collect())
    }

    #[test]
    fn an_agent_browser_opens_behind_what_the_user_is_looking_at_and_typing_in() {
        type Arrange = fn(&mut ShellState);
        let cases: [(&str, Arrange); 2] = [
            ("its chat in another tab", |shell| {
                open_chat(shell, "c1");
                open_chat(shell, "c2");
            }),
            ("its chat in view", |shell| open_chat(shell, "c1")),
        ];
        for (name, arrange) in cases {
            let mut rig = shell_rig();
            arrange(&mut rig.shell);
            rig.shell.keyboard.press();
            rig.shell.keyboard.release();
            let before = what_the_user_sees(&rig.shell);
            let browser = rig.shell.open_agent_browser("c1", None).unwrap();
            assert!(
                rig.shell.layout().pane(&browser).is_some(),
                "{name}: opened"
            );
            assert_eq!(what_the_user_sees(&rig.shell), before, "{name}: unmoved");
            let keys = rig.shell.keyboard.held();
            assert_eq!(keys, Keyboard::Shell, "{name}: keys stay");
        }
    }

    #[test]
    fn the_peer_sees_the_tabs_as_they_open_change_and_close() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "c1");
        let session = rig.shell.open_peer_session(Arc::new(Nobody));
        assert!(session.tabs.borrow().is_empty());
        let url = PageUrl::parse("http://a.test/").unwrap();
        let pane = rig.shell.open_agent_browser("c1", Some(&url)).unwrap();
        assert!(pane.as_str().starts_with('b'), "a browser id");
        rig.shell.publish_tabs();
        let seen = session.tabs.borrow().clone();
        assert_eq!(
            seen.iter()
                .map(|tab| (tab.id.as_str(), tab.url.as_str()))
                .collect::<Vec<_>>(),
            [(pane.as_str(), "http://a.test/")]
        );
        rig.shell.close_pane(pane);
        rig.shell.publish_tabs();
        assert!(session.tabs.borrow().is_empty());
    }
}
