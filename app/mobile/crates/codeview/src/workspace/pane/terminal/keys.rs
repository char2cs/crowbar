use std::rc::Rc;

use gpui::{App, AppContext as _, Context, Entity, WeakEntity, Window};
use panehost::chat_of_pane;
use protocol::PaneId;
use sheet::{Request, Shortcut};
use terminalview::TerminalView;

use crate::terminal_page::TerminalPage;
use crate::terminal_page::said::Said;
use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub(crate) fn terminal_page(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Entity<TerminalPage>> {
        if let Some(page) = self.terminal_pages.get(pane) {
            return Some(page.clone());
        }
        let view = self.terminals.view(pane, cx)?;
        let page = self.page_over((pane, view), window, cx);
        self.terminal_pages.insert(pane.clone(), page.clone());
        Some(page)
    }

    fn hear_only_while_online(
        &self,
        pane: &PaneId,
        view: &Entity<TerminalView>,
        cx: &mut Context<'_, Self>,
    ) {
        let (is_online, chat) = (
            Rc::clone(&self.is_online),
            chat_of_pane(self.layout(), pane),
        );
        let is_heard = move || chat.as_deref().is_some_and(|chat| is_online(chat));
        view.update(cx, |view, _| view.type_only_while(Rc::new(is_heard)));
    }

    pub(crate) fn page_over(
        &self,
        (pane, view): (&PaneId, Entity<TerminalView>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Entity<TerminalPage> {
        self.hear_only_while_online(pane, &view, cx);
        let page = cx.new(|cx| TerminalPage::new(view, window, cx));
        let heard = cx.subscribe(&page, |this, page, said, cx| {
            this.terminal_said(&page, said, cx);
        });
        heard.detach();
        page
    }

    pub(crate) fn claim_shown_terminal(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        let shown = self.shown_pane().filter(|_| self.pages.code.is_some());
        let shown = shown.filter(|pane| self.terminals.is_terminal(pane));
        if self.claimed == shown {
            return;
        }
        let page = shown
            .as_ref()
            .and_then(|pane| self.terminal_pages.get(pane));
        if let Some(page) = page {
            page.read(cx).claim_size(cx);
        }
        self.claimed = shown;
    }

    pub(crate) fn take_the_size_back(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        self.claimed = None;
        self.claim_shown_terminal(cx);
    }

    fn terminal_said(
        &mut self,
        page: &Entity<TerminalPage>,
        said: &Said,
        cx: &mut Context<'_, Self>,
    ) {
        let page = page.downgrade();
        match said.clone() {
            Said::Keys(items) => {
                self.typing = Some(page);
                cx.notify();
                cx.emit(Event::Ask(Box::new(Request::Keys { items })));
            },
            Said::Left if self.typing.as_ref() == Some(&page) => self.stop_typing(cx),
            Said::Left => {},
            Said::LookUp(selected) => Self::look_up(&selected, cx),
            Said::Held { at, offered } => {
                self.ask(Inquiry::EditTerminal { page, at, offered }, cx);
            },
        }
    }

    fn stop_typing(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.typing = None;
        cx.notify();
        cx.emit(Event::Ask(Box::new(Request::Keys { items: Vec::new() })));
    }

    pub(crate) fn drop_closed_terminals(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.layout.layout();
        self.terminal_pages
            .retain(|pane, _| layout.pane(pane).is_some());
        let Some(typing) = &self.typing else {
            return;
        };
        let mut pages = self.terminal_pages.values();
        if !pages.any(|page| page.downgrade() == *typing) {
            self.stop_typing(cx);
        }
    }

    #[must_use]
    pub fn shortcuts(
        &self,
        cx: &App,
    ) -> Vec<Shortcut> {
        let typing = self.typing.as_ref().and_then(WeakEntity::upgrade);
        typing.map_or_default(|page| page.read(cx).chords(cx))
    }

    pub(crate) fn key_pressed(
        &self,
        key: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let typing = self.typing.as_ref().and_then(WeakEntity::upgrade);
        if let Some(page) = typing {
            page.update(cx, |page, cx| page.press(key, cx));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_key_without_a_terminal_goes_nowhere(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.press_key("escape");
        assert_eq!(screen.text_of("a.rs"), "saved");
        assert_eq!(screen.offered_keys(), [] as [String; 0]);
    }
}
