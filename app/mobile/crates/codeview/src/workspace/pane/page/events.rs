use editorview::DocumentRequest;
use gpui::{Context, Window};
use ideshell::page_toast;
use panehost::{HostEvent, Inbound, Keyboard, MenuAsk, PageNotice};
use protocol::{DisplayText, PaneId};
use store::extensions::PageCall;
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub(crate) fn page_said(
        &mut self,
        said: Inbound,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let events = self.pages.host.handle_ipc(said, self.layout.layout());
        let events = events.or_tell("hearing a page").unwrap_or_default();
        let documents: Vec<_> = events.iter().filter_map(DocumentRequest::of_page).collect();
        self.pages_did(events, cx);
        for request in documents {
            self.document_asked(request, window, cx);
        }
    }

    pub(crate) fn page_menu_asked(
        &mut self,
        ask: MenuAsk,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.ask(Inquiry::PageMenu(ask), cx);
    }

    pub(crate) fn page_noticed(
        &mut self,
        notice: PageNotice,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.pages
            .host
            .take_notice(notice)
            .or_tell("following a page");
        self.sync(cx);
    }

    pub(crate) fn pages_did(
        &mut self,
        events: Vec<HostEvent>,
        cx: &mut Context<'_, Self>,
    ) {
        let chat = self.chat();
        let changes: Vec<_> = events.iter().filter_map(HostEvent::layout_change).collect();
        let has_changed = !changes.is_empty();
        for change in changes {
            self.layout.apply(change).or_tell("keeping a page's state");
        }
        for event in events {
            self.follow_the_chat(chat.as_ref(), &event, cx);
            self.page_did(event, cx);
        }
        if has_changed {
            cx.emit(Event::Changed);
            cx.notify();
        }
    }

    fn page_did(
        &mut self,
        event: HostEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            HostEvent::TitleChanged { ref pane, .. } if self.dialog().as_ref() == Some(pane) => {
                cx.emit(Event::Page(Box::new(event)));
            },
            HostEvent::TitleChanged { pane, title } => {
                self.titles.set(pane, title);
                cx.notify();
            },
            HostEvent::DirtyChanged { pane, dirty: true } => self.turned_dirty(pane, cx),
            HostEvent::DirtyChanged { pane, dirty: false } => self.turned_clean(&pane, cx),
            HostEvent::Mounted { ref pane } => {
                self.pages.docks.remove(pane);
                self.send_page_text(pane, cx);
                cx.emit(Event::Page(Box::new(event)));
            },
            HostEvent::OpenRequested { from, open } => self.page_opens(from, open, cx),
            HostEvent::CommandRequested { pane, command } => {
                self.page_commands(pane, command.as_str(), cx);
            },
            HostEvent::OpenExternal { url } => {
                cx.emit(Event::OpenLink(url.as_str().to_owned()));
            },
            HostEvent::PageFocused { ref pane } => {
                self.hold_keyboard(Keyboard::Panel(pane.clone()), cx);
                cx.emit(Event::Page(Box::new(event)));
            },
            HostEvent::BrowserPage { pane, update } => self.browsed(&pane, update, cx),
            HostEvent::PageRequested { .. } => Self::page_calls(event, cx),
            HostEvent::SlotActionRequested { .. } => self.page_acts(event, cx),
            other => self.page_told(other, cx),
        }
    }

    fn page_told(
        &mut self,
        event: HostEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            HostEvent::ToastShown { pane, toast } => {
                let key = toast_key(&pane, &toast.key);
                let shown = page_toast(&toast);
                self.toasts
                    .update(cx, |toasts, cx| toasts.show(key, shown, cx));
            },
            HostEvent::ToastClosed { pane, key } => {
                let key = toast_key(&pane, &key);
                self.toasts.update(cx, |toasts, cx| toasts.clear(&key, cx));
            },
            HostEvent::DockChanged { pane, height } => {
                self.pages.docks.insert(pane, height);
                cx.emit(Event::Changed);
            },
            HostEvent::OpenRefused {
                pane,
                title,
                message,
            } => {
                let said = ToastContent::new(ToastKind::Error, message.to_string());
                self.withdraw(&pane, titled(said, title), cx);
            },
            other => cx.emit(Event::Page(Box::new(other))),
        }
    }

    pub(crate) fn withdraw(
        &mut self,
        pane: &PaneId,
        said: ToastContent,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_toast(&format!("refused:{pane}"), said, cx);
        self.layout
            .withdraw(pane)
            .or_tell("taking back a refused tab");
        self.refresh(cx);
        cx.emit(Event::Changed);
    }

    fn page_calls(
        event: HostEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let HostEvent::PageRequested {
            pane,
            id,
            extension,
            method,
            params,
            thread,
            folder,
        } = event
        else {
            return;
        };
        cx.emit(Event::PageCall(Box::new(PageCall {
            extension: extension.as_str().to_owned(),
            action: method.as_str().to_owned(),
            values: Some(params).filter(|values| !values.is_null()),
            thread,
            folder,
            pane: pane.as_str().to_owned(),
            request: id,
        })));
    }
}

fn titled(
    said: ToastContent,
    title: Option<DisplayText>,
) -> ToastContent {
    match title {
        Some(title) => said.titled(title.to_string()),
        None => said,
    }
}

fn toast_key(
    pane: &PaneId,
    key: &DisplayText,
) -> String {
    format!("page:{pane}:{key}")
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::RequestId;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn what_the_chat_asks_of_its_shell_goes_to_the_one_who_shows_it(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let chat = screen.chat();
        screen.page_says(&chat, r#"{"sdk":1,"kind":"sheet.close","id":3}"#);
        let dropped = HostEvent::WishDropped {
            pane: chat,
            id: RequestId::new(3),
        };
        assert_eq!(screen.passed_on(), [dropped]);
    }

    #[gpui::test]
    fn a_panel_that_shows_a_toast_shows_it_among_the_phone_s(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let panel = screen.show_panel();
        let toast = r#"{"sdk":1,"kind":"shell.toast","key":"k","tone":"error","title":"Push failed","pinned":false}"#;
        screen.page_says(&panel, toast);
        assert_eq!(screen.toasts(), ["Push failed"]);
        let close = r#"{"sdk":1,"kind":"shell.toastClose","key":"k"}"#;
        screen.page_says(&panel, close);
        assert_eq!(screen.toasts(), [] as [String; 0]);
    }

    #[gpui::test]
    fn a_page_that_refuses_to_open_leaves_no_tab_over_a_restart(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("notes.md");
        let page = screen.shown_page();
        assert!(screen.saved().pane(&page).is_some());
        let refused = r#"{"sdk":1,"kind":"pane.openRefused","message":"It is too large"}"#;
        screen.page_says(&page, refused);
        assert_eq!(screen.toasts(), ["It is too large"]);
        assert!(screen.saved().pane(&page).is_none());
    }
}
