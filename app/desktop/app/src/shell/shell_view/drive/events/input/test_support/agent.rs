use std::sync::Arc;

use browser::PageUrl;
use browseragent::{AgentCommand, AgentOp, DomOp, Expectation, Replies};
use protocol::PaneId;
use serde_json::json;
use webview::{Call, Kind, PageEvent};

use crate::shell::inbox::request::agent_requests::AgentRequests;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_view::test_support::Opened;

const FIRST: &str = "https://first.test/";
pub(crate) const SECOND: &str = "https://second.test/";

pub(crate) struct Agent {
    replies: Arc<Replies>,
    waits: Vec<Expectation>,
    pub(crate) tab: Option<PaneId>,
}

impl Agent {
    pub(crate) fn attach(opened: &mut Opened) -> Self {
        let session = opened.shell.update(&mut opened.window, |shell, _| {
            let commands = AgentRequests::new(shell.requests.clone());
            shell.state.open_peer_session(Arc::new(commands))
        });
        Self {
            replies: session.replies,
            waits: Vec::new(),
            tab: None,
        }
    }

    pub(crate) fn ask(
        &mut self,
        opened: &mut Opened,
        op: AgentOp,
    ) {
        let id = self.waits.len().to_string();
        self.waits.push(self.replies.register(&id, None));
        let tab = self.tab.as_ref().map(ToString::to_string);
        let command = AgentCommand {
            id,
            chat_id: "t1".into(),
            tab: tab.unwrap_or_default(),
            op,
        };
        opened.shell.read_with(&opened.window, |shell, _| {
            send(&shell.requests, ShellRequest::Agent(command));
        });
        opened.window.run_until_parked();
    }

    fn page(
        &mut self,
        opened: &mut Opened,
        op: DomOp,
    ) {
        let args = json!({"ref": "e1", "text": "a", "key": "Tab"});
        self.ask(opened, AgentOp::Page { op, args });
    }
}

pub(crate) fn hears(
    opened: &mut Opened,
    events: impl IntoIterator<Item = PageEvent>,
) {
    let calls = opened.mock.calls();
    let view = calls.iter().rev().find_map(|call| match call {
        Call::Create {
            id,
            kind: Kind::Browser,
            ..
        } => Some(*id),
        _ => None,
    });
    let view = view.expect("the agent's page");
    for event in events {
        opened.mock.simulate_page(view, event).unwrap();
        opened.window.run_until_parked();
    }
}

fn loads(
    opened: &mut Opened,
    url: &str,
) {
    let title = PageEvent::Title(url.into());
    let (loading, loaded) = (
        PageEvent::Loading(url.into()),
        PageEvent::Loaded(url.into()),
    );
    hears(opened, [loading, title, loaded]);
}

fn fresh(url: &str) -> AgentOp {
    AgentOp::Open {
        url: PageUrl::parse(url).ok(),
        new_tab: true,
    }
}

pub(crate) fn again(url: Option<&str>) -> AgentOp {
    AgentOp::Open {
        url: url.map(|url| PageUrl::parse(url).unwrap()),
        new_tab: false,
    }
}

pub(crate) fn opens(
    agent: &mut Agent,
    opened: &mut Opened,
) {
    agent.ask(opened, fresh(FIRST));
    let tabs = opened.shell.read_with(&opened.window, |shell, _| {
        let tabs = shell.state.browser_tabs();
        tabs.last().map(|tab| PaneId::new(&tab.id).unwrap())
    });
    agent.tab = tabs;
    loads(opened, FIRST);
}

fn follows_a_link(
    agent: &mut Agent,
    opened: &mut Opened,
) {
    agent.page(opened, DomOp::Click);
    hears(opened, [PageEvent::Moved("https://first.test/next".into())]);
    let window = PageEvent::NewWindow("https://popup.test/".into());
    hears(opened, [window]);
}

fn navigates(
    agent: &mut Agent,
    opened: &mut Opened,
) {
    let url = PageUrl::parse(SECOND).unwrap();
    agent.ask(opened, AgentOp::Navigate { url });
    loads(opened, SECOND);
}

pub(crate) type Step = (&'static str, fn(&mut Agent, &mut Opened));

pub(crate) const WORK: [Step; 12] = [
    ("opens a tab", opens),
    ("asks for the tab again", |agent, opened| {
        agent.ask(opened, again(None));
    }),
    ("follows a link", follows_a_link),
    ("types", |agent, opened| agent.page(opened, DomOp::Type)),
    ("presses a key", |agent, opened| {
        agent.page(opened, DomOp::PressKey);
    }),
    ("scrolls", |agent, opened| agent.page(opened, DomOp::Scroll)),
    ("navigates", navigates),
    ("goes back", |agent, opened| {
        agent.ask(opened, AgentOp::Back);
        loads(opened, FIRST);
    }),
    ("reloads", |agent, opened| {
        agent.ask(opened, AgentOp::Reload);
        loads(opened, FIRST);
    }),
    ("evaluates", |agent, opened| {
        agent.ask(opened, AgentOp::Eval { js: "1".into() });
    }),
    ("takes a picture", |agent, opened| {
        agent.ask(opened, AgentOp::Screenshot);
    }),
    ("closes the tab", |agent, opened| {
        agent.ask(opened, AgentOp::Close);
    }),
];
