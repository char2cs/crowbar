use gpui::{Context, Window};
use layout::Command;
use panehost::with_session;
use protocol::PaneId;
use ptysession::Report;
use terminalview::{Event as Told, TerminalRequest};
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;
use crate::workspace::question::inquiry::Inquiry;

pub(crate) const TERMINAL: &str = "terminal";

impl Workspace {
    pub(crate) fn terminal_asked(
        &mut self,
        request: TerminalRequest,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            TerminalRequest::Event { pane, event } => self.terminal_told(&pane, event, cx),
            TerminalRequest::Session { pane, report } => self.session_told(&pane, &report, cx),
        }
    }

    fn terminal_told(
        &mut self,
        pane: &PaneId,
        event: Told,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            Told::OpenUrl { url, position } => {
                self.ask(link(pane.clone(), url, position), cx);
            },
            Told::OpenFile { path, line } => self.open_printed((pane, &path), line, cx),
            Told::Exited(_) => self.close_terminal(pane, cx),
            _ => {},
        }
    }

    fn session_told(
        &mut self,
        pane: &PaneId,
        report: &Report,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(said) = TerminalRequest::notice_of(report) {
            self.show_toast(TERMINAL, said, cx);
        }
        match report {
            Report::Bound(session) => self.remember_session(pane, session, cx),
            Report::Gone => self.close_terminal(pane, cx),
            Report::Reattaching if self.claimed.as_ref() == Some(pane) => {
                self.take_the_size_back(cx);
            },
            Report::Reattaching | Report::Failed(_) | Report::StopFailed(_) => {},
        }
    }

    fn close_terminal(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        if self.layout().pane(pane).is_some() {
            self.close_at_once(pane.clone(), cx);
        }
    }

    fn remember_session(
        &mut self,
        pane: &PaneId,
        session: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let instance = self.layout().pane(pane);
        let state = instance.and_then(|instance| with_session(instance, session));
        let Some(state) = state else {
            return;
        };
        let pane = pane.clone();
        self.layout
            .apply(Command::SetPaneState { pane, state })
            .or_tell("remembering a terminal");
        self.ids.follow(self.layout.layout());
        cx.emit(Event::Changed);
    }

    pub(crate) fn refuses_loopback(
        &self,
        pane: &PaneId,
        url: &str,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let page = browser::PageUrl::parse(url);
        let is_loopback = page.is_ok_and(|page| page.is_loopback());
        let of_thread = self.ids.owner_of(pane).is_some();
        let host = self.thread.as_ref().map(|thread| &thread.host);
        let Some(host) = host.filter(|_| is_loopback && of_thread) else {
            return false;
        };
        let text = format!("This link is on {host}, not on this device.");
        let said = ToastContent::new(ToastKind::Info, text);
        self.show_toast(TERMINAL, said, cx);
        true
    }
}

fn link(
    pane: PaneId,
    url: String,
    at: gpui::Point<gpui::Pixels>,
) -> Inquiry {
    let at = sheet::Point {
        x: at.x.into(),
        y: at.y.into(),
    };
    Inquiry::Link { pane, url, at }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ptysession::Report;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_terminal_remembers_its_session_and_goes_when_it_ends(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        screen.session_told(Report::Bound("s1".to_owned()));
        let pane = screen.shown_pane();
        assert_eq!(screen.session_of(&pane).as_deref(), Some("s1"));
        screen.session_told(Report::Gone);
        assert_eq!(screen.tabs(), ["New tab"]);
    }
}
