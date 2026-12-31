use gpui::{AppContext as _, Entity};
use protocol::PaneId;
use ptysession::Report;
use stage::Page;
use terminalview::{Event, Link, TerminalRequest, TerminalView};

use crate::terminal_page::TerminalPage;
use crate::test_support::doubles::daemon::Daemon;
use crate::test_support::screen::Screen;
use crate::workspace::Workspace;

impl Screen<'_> {
    pub(crate) fn connect_terminal(&mut self) -> Daemon {
        let pane = self.shown_pane();
        let (link, peer) = Link::open();
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            let settings = workspace.choices.terminal.clone();
            let view = cx.new(|cx| TerminalView::new(link, settings, cx));
            let page = Workspace::page_over(view, window, cx);
            workspace.terminal_pages.insert(pane, page);
            cx.notify();
        });
        self.settle();
        Daemon::new(peer)
    }

    pub(crate) fn terminal_family(&mut self) -> String {
        self.workspace.read_with(self.cx, |workspace, _| {
            workspace.choices.terminal.font_family.clone()
        })
    }

    pub(crate) fn session_told(
        &mut self,
        report: Report,
    ) {
        let pane = self.shown_pane();
        self.terminal_asks(TerminalRequest::Session { pane, report });
    }

    pub(crate) fn session_of(
        &mut self,
        pane: &PaneId,
    ) -> Option<String> {
        let state = self.state_of(pane);
        let session = state.get(panehost::TERMINAL_SESSION)?.as_str()?;
        Some(session.to_owned())
    }

    pub(crate) fn link_tapped(
        &mut self,
        url: &str,
    ) {
        let position = gpui::Point::default();
        let url = url.to_owned();
        self.terminal_says(Event::OpenUrl { url, position });
    }

    pub(crate) fn file_tapped(
        &mut self,
        path: &str,
    ) {
        let path = path.to_owned();
        self.terminal_says(Event::OpenFile { path, line: None });
    }

    pub(crate) fn agent_terminal(
        &mut self,
        thread: &str,
        session: &str,
    ) -> Entity<TerminalPage> {
        let view = self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.agent_terminal((thread, session), window, cx)
        });
        view.expect("the agent has a terminal")
    }

    pub(crate) fn show(
        &mut self,
        page: &Entity<TerminalPage>,
    ) {
        let page = page.clone();
        self.stand
            .update(self.cx, |stand, _| stand.chat = Some(page));
        self.turn_away(Page::Code);
        self.press("terminal");
    }

    fn terminal_says(
        &mut self,
        event: Event,
    ) {
        let pane = self.shown_pane();
        self.terminal_asks(TerminalRequest::Event { pane, event });
    }

    fn terminal_asks(
        &mut self,
        request: TerminalRequest,
    ) {
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.terminal_asked(request, window, cx);
        });
        self.settle();
    }
}
