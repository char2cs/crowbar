use gpui::Context;
use layout::THREAD_ID;
use panehost::{HostEvent, IdeTab, PaneSpec, chat_of_pane, chat_type, tab_context};
use protocol::{PaneId, PaneOpen, Params};
use store::extensions::SlotAction;

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub(crate) fn open_beside(
        &mut self,
        from: &PaneId,
        (tab, extra): (&IdeTab, Params),
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.layout().tab_of(from);
        let Some(context) = tab_context(self.layout(), shown, from) else {
            return;
        };
        let opened = tab.open_commands(self.layout(), &context, (extra, &self.serials));
        self.apply(opened.or_tell("opening a page").unwrap_or_default(), cx);
    }

    pub fn keep_a_chat_ready(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(chat) = chat_type().or_tell("keeping a chat ready") {
            self.pages.host.keep_ready(chat);
            self.sync(cx);
        }
    }

    pub(crate) fn page_opens(
        &mut self,
        from: PaneId,
        open: PaneOpen,
        cx: &mut Context<'_, Self>,
    ) {
        if open.type_id.extension().is_some() {
            return self.page_opens_own(from, open, cx);
        }
        if open.type_id.is_chat() {
            let named = open.params.get(THREAD_ID).map(str::to_owned);
            return named
                .into_iter()
                .for_each(|thread| cx.emit(Event::OpenThread(thread)));
        }
        let of_pane = chat_of_pane(self.layout(), &from);
        let shown = self.thread.as_ref().map(|thread| thread.id.clone());
        let Some(chat) = of_pane.or(shown) else {
            return;
        };
        let spec = PaneSpec::requested(&chat, open, &self.serials);
        if let Some(spec) = spec.or_tell("opening what a page asked for") {
            self.open(Ok(spec), cx);
            cx.emit(Event::Turn(stage::Page::Code));
        }
    }

    fn page_opens_own(
        &mut self,
        from: PaneId,
        open: PaneOpen,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = self.pages.host.own_ide_tab(&from, &open.type_id) else {
            tracing::warn!(%from, "a page may open only its own extension's tabs");
            return;
        };
        self.open_extension_tab(Some(from), (&tab, open.params), cx);
    }

    pub fn act(
        &mut self,
        pane: PaneId,
        action: SlotAction,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = self.pages.host.ide_tab_opened_by(&action.action) else {
            return cx.emit(Event::Act { pane, action });
        };
        let mut params = action.params.into_iter();
        let params = params.try_fold(Params::default(), |all, (key, value)| all.with(key, value));
        let params = params.or_tell("opening a page").unwrap_or_default();
        self.open_extension_tab(Some(pane), (&tab, params), cx);
    }

    pub(crate) fn page_acts(
        &mut self,
        event: HostEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let HostEvent::SlotActionRequested {
            pane,
            extension_id,
            action,
            params,
        } = event
        else {
            return;
        };
        let action = SlotAction {
            extension: extension_id.as_str().to_owned(),
            action: action.as_str().to_owned(),
            params,
        };
        self.act(pane, action, cx);
    }

    pub(crate) fn page_commands(
        &mut self,
        pane: PaneId,
        command: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = self.pages.host.ide_tab_opened_by(command) else {
            let command = command.to_owned();
            return cx.emit(Event::Command { pane, command });
        };
        self.open_extension_tab(Some(pane), (&tab, Params::default()), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use panehost::HostEvent;
    use protocol::PaneId;

    use crate::test_support::screen::Screen;
    use crate::workspace::part::event::Event;

    #[gpui::test]
    fn an_extension_s_panel_opens_a_diff_beside_the_other_tabs(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.open_file("a.rs");
        let panel = screen.show_panel();
        let open =
            r#"{"sdk":1,"kind":"pane.open","typeId":"ext.git.diff","params":{"commit":"abc123"}}"#;
        screen.page_says(&panel, open);
        assert_eq!(screen.tabs().len(), 2, "{:?}", screen.tabs());
        assert_eq!(screen.turned(), Some(stage::Page::Code));
        let shown = screen.shown_pane();
        assert_eq!(screen.param_of(&shown, "commit").as_deref(), Some("abc123"));
        screen.page_says(&panel, open);
        assert_eq!(screen.tabs().len(), 2, "the same diff is not opened twice");
    }

    fn asks_for(
        screen: &mut Screen<'_>,
        asked: &str,
    ) -> PaneId {
        let panel = screen.show_panel();
        let open = format!(
            r#"{{"sdk":1,"kind":"pane.open","typeId":"ext.git.diff","params":{{"file":"YQ","asked":"{asked}"}}}}"#
        );
        screen.page_says(&panel, &open);
        screen.turn_to_code();
        screen.shown_pane()
    }

    #[gpui::test]
    fn an_open_tab_is_told_every_wish_of_the_panel(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let tab = asks_for(&mut screen, "1");
        screen.say_ready(&tab);
        for asked in ["2", "3"] {
            assert_eq!(asks_for(&mut screen, asked), tab);
            let wish = format!(r#"\"asked\":\"{asked}\""#);
            assert!(screen.told(&tab).contains(&wish), "{asked}");
        }
    }

    #[gpui::test]
    fn an_action_of_a_page_opens_the_tab_it_names_or_goes_to_the_owner(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let chat = screen.chat();
        let press = |action: &str| {
            format!(
                r#"{{"sdk":1,"kind":"slot.action","extensionId":"git","action":"{action}","params":{{"commit":"abc123"}}}}"#
            )
        };
        screen.page_says(&chat, &press("git.retry"));
        assert_eq!(screen.acts(), [(chat.clone(), "git.retry".to_owned())]);
        assert_eq!(screen.turned(), None);
        screen.page_says(&chat, &press("git.openDiff"));
        let shown = screen.shown_pane();
        assert_eq!(screen.param_of(&shown, "commit").as_deref(), Some("abc123"));
        assert_eq!(screen.turned(), Some(stage::Page::Code));
        assert_eq!(screen.acts().len(), 1);
    }

    #[gpui::test]
    fn a_thread_a_page_opens_goes_to_the_owner_and_is_no_tab(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let (chat, tabs) = (screen.chat(), screen.tabs());
        screen.page_says(
            &chat,
            r#"{"sdk":1,"kind":"pane.open","typeId":"core.chat","params":{"threadId":"t2"}}"#,
        );
        let opened = |event: &Event| matches!(event, Event::OpenThread(id) if id == "t2");
        assert_eq!(screen.count(opened), 1);
        assert_eq!(screen.tabs(), tabs);
        assert_eq!(screen.turned(), None);
    }

    #[gpui::test]
    fn the_owner_hears_that_a_page_is_ready(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let pane = screen.chat();
        assert_eq!(screen.passed_on(), []);
        screen.say_ready(&pane);
        assert_eq!(screen.passed_on(), [HostEvent::Mounted { pane }]);
    }
}
