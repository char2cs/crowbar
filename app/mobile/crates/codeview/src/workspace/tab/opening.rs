use editorview::EditorTarget;
use gpui::Context;
use ideshell::IdeMenuAction;
use layout::Command;
use panehost::{IdeTab, PaneSpec, tab_context};
use protocol::{PaneId, Params};
use stage::Page;

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::section::Section;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub fn open_file(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thread) = &self.thread else {
            return;
        };
        let spec = PaneSpec::editor(&thread.id, path);
        self.open(spec, cx);
        cx.emit(Event::Turn(Page::Code));
    }

    pub(crate) fn toggle_folder(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.order(sidebar::Command::ToggleDirectory(path.to_owned()), cx);
    }

    pub fn show_section(
        &mut self,
        section: Section,
        cx: &mut Context<'_, Self>,
    ) {
        self.section = section;
        self.refresh(cx);
    }

    pub(crate) fn show_new_tab(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(pane) = self.chat() {
            self.apply(vec![Command::ShowIdeMenu { pane }], cx);
        }
    }

    pub(crate) fn choose(
        &mut self,
        action: IdeMenuAction,
        cx: &mut Context<'_, Self>,
    ) {
        match action {
            IdeMenuAction::OpenFile => {
                self.show_section(Section::Files, cx);
                cx.emit(Event::Turn(Page::Files));
            },
            IdeMenuAction::NewFile => self.open_untitled(cx),
            IdeMenuAction::Terminal => self.open_terminal(None, cx),
            IdeMenuAction::Browser => self.open_browser(None, cx),
            IdeMenuAction::ReopenClosed => self.reopen(cx),
        }
    }

    pub(crate) fn offers(
        &self,
        action: IdeMenuAction,
    ) -> bool {
        let page = self.thread.as_ref().and_then(|thread| thread.page.as_ref());
        let is_in_a_folder = page.is_some_and(|(kind, _)| kind.is_folder());
        let has_closed = self.offers_reopening();
        match action {
            IdeMenuAction::ReopenClosed => has_closed,
            _ => !is_in_a_folder,
        }
    }

    pub(crate) fn offered_tabs(&self) -> Vec<IdeTab> {
        let context = self.chat().and_then(|chat| {
            let shown = self.layout().tab_of(&chat);
            tab_context(self.layout(), shown, &chat)
        });
        context.map_or_else(Vec::new, |context| {
            self.pages.host.offered_ide_tabs(&context)
        })
    }

    pub(crate) fn open_extension_tab(
        &mut self,
        from: Option<PaneId>,
        (tab, extra): (&IdeTab, Params),
        cx: &mut Context<'_, Self>,
    ) {
        let known = from.filter(|from| self.layout().pane(from).is_some());
        let Some(from) = known.or_else(|| self.chat()) else {
            return;
        };
        let shown = self.layout().tab_of(&from);
        let Some(context) = tab_context(self.layout(), shown, &from) else {
            return;
        };
        let opened = tab.open_commands(self.layout(), &context, (extra, &self.serials));
        self.apply(opened.or_tell("opening a page").unwrap_or_default(), cx);
        cx.emit(Event::Turn(Page::Code));
    }

    pub(crate) fn open_browser(
        &mut self,
        url: Option<&str>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thread) = &self.thread else {
            return;
        };
        let spec = PaneSpec::agent_browser(&self.serials.next_browser(), &thread.id, url);
        self.open(spec, cx);
    }

    pub(crate) fn open_terminal_in(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let folder = Some(folder).filter(|folder| !folder.is_empty());
        self.open_terminal(folder, cx);
        cx.emit(Event::Turn(Page::Code));
    }

    fn open_terminal(
        &mut self,
        folder: Option<&str>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thread) = &self.thread else {
            return;
        };
        let id = format!("t{}", self.serials.next_pane());
        let spec = PaneSpec::terminal(&id, &thread.id, folder);
        self.open(spec, cx);
    }

    fn open_untitled(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thread) = &self.thread else {
            return;
        };
        let name = EditorTarget::free_untitled_name(self.layout());
        let spec = PaneSpec::untitled(&thread.id, (&name, &name));
        self.open(spec, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_new_tab_opens_what_it_offers(cx: &mut TestAppContext) {
        let cases = [
            ("new-file", vec!["Untitled"]),
            ("terminal", vec!["Terminal 1"]),
            ("browser", vec!["Browser"]),
        ];
        for (entry, tabs) in cases {
            let mut screen = Screen::open(cx);
            screen.press(&format!("open {entry}"));
            assert_eq!(screen.tabs(), tabs, "{entry}");
        }
    }

    #[gpui::test]
    fn open_file_turns_to_the_files(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open open-file");
        assert_eq!(screen.turned(), Some(stage::Page::Files));
    }
}
