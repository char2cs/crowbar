use gpui::Context;
use panehost::{PaneSpec, chat_of_pane};
use protocol::{PaneId, PaneOpen, Params};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub(crate) fn page_opens(
        &mut self,
        from: PaneId,
        open: PaneOpen,
        cx: &mut Context<'_, Self>,
    ) {
        if open.type_id.extension().is_some() {
            return self.page_opens_own(from, open, cx);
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

    use crate::test_support::screen::Screen;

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
}
