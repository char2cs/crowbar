use gpui::{ClipboardItem, Context};
use layout::{Command, PaneGroup};
use panehost::ExtensionEvent;
use protocol::{EventName, ExtensionId, ExtensionStatus, PaneId, Params, SpaceId};
use stage::Page;
use store::Outcome;

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::section::Section;
use crate::workspace::part::trouble::Trouble as _;

const NEWS: &str = "telling the pages news";
const EXTENSION: &str = "opening an extension's page";

impl Workspace {
    pub fn hear(
        &mut self,
        outcome: Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            Outcome::FileChanged { thread, path } => {
                self.editors.disk_changed((&thread, Some(&path)), cx);
            },
            Outcome::CopyText(text) => cx.write_to_clipboard(ClipboardItem::new_string(text)),
            Outcome::FilesSynced { thread } => self.editors.disk_changed((&thread, None), cx),
            Outcome::FileMoved(moved) => self.file_moved(&moved, cx),
            Outcome::OpenIdeTab {
                extension,
                tab,
                params,
            } => self.follow_tab((&extension, &tab), params, cx),
            Outcome::ShowPanel(panel) => {
                self.show_section(Section::Panel(panel), cx);
                cx.emit(Event::Turn(Page::Files));
            },
            Outcome::AskedFrom { then, .. } => self.hear(*then, cx),
            Outcome::PageAnswered {
                pane,
                request,
                result,
            } => {
                let pane = PaneId::new(pane).map_err(panehost::Error::from);
                let events = pane.and_then(|pane| self.pages.host.answer(&pane, request, result));
                let events = events.or_tell("answering a page").unwrap_or_default();
                self.pages_did(events, cx);
            },
            Outcome::ExtensionEvent { .. } => self.tell_the_news(outcome),
            _ => {},
        }
    }

    pub fn show_status(
        &mut self,
        status: &ExtensionStatus,
    ) {
        let everywhere = |_: &PaneId| true;
        self.pages
            .host
            .extension_status(status, &everywhere, self.layout.layout())
            .or_tell("telling the pages about an extension");
    }

    pub fn close_withdrawn(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let mut withdrawn = self.pages.host.withdrawn_tab_closes(self.layout());
        let tabs = self.group().map_or_default(PaneGroup::tabs).to_vec();
        withdrawn
            .retain(|close| matches!(close, Command::ClosePane { pane } if tabs.contains(pane)));
        if !withdrawn.is_empty() {
            self.apply(withdrawn, cx);
        }
    }

    fn follow_tab(
        &mut self,
        (extension, tab): (&str, &str),
        params: Vec<(String, String)>,
        cx: &mut Context<'_, Self>,
    ) {
        let extension = ExtensionId::new(extension).or_tell(EXTENSION);
        let tab = extension.and_then(|extension| self.pages.host.ide_tab(&extension, tab));
        let mut params = params.into_iter();
        let extra = params.try_fold(Params::default(), |all, (key, value)| all.with(key, value));
        let extra = extra.or_tell(EXTENSION);
        if let Some((tab, extra)) = tab.zip(extra) {
            self.open_extension_tab(self.shown_pane(), (&tab, extra), cx);
        }
    }

    fn tell_the_news(
        &self,
        outcome: Outcome,
    ) {
        let Outcome::ExtensionEvent {
            extension,
            space,
            name,
            payload,
            ..
        } = outcome
        else {
            return;
        };
        let extension = ExtensionId::new(extension).or_tell(NEWS);
        let name = EventName::new(name).or_tell(NEWS);
        let Some((extension_id, name)) = extension.zip(name) else {
            return;
        };
        let event = ExtensionEvent {
            extension_id,
            space_id: SpaceId::new(space).or_tell(NEWS),
            name,
            payload,
        };
        let told = self.pages.host.deliver_event(event);
        told.or_tell(NEWS);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::ExtensionPanel;
    use store::Outcome;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn what_an_action_leads_to_is_shown_here(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.hear(Outcome::ShowPanel(ExtensionPanel::new("git", "changes")));
        assert_eq!(screen.turned(), Some(stage::Page::Files));
        screen.hear(Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "diff".to_owned(),
            params: vec![("path".to_owned(), "b.rs".to_owned())],
        });
        let shown = screen.shown_pane();
        assert_eq!(screen.param_of(&shown, "path").as_deref(), Some("b.rs"));
    }

    #[gpui::test]
    fn the_content_of_a_file_that_was_copied_can_be_pasted(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.hear(Outcome::CopyText("fn main() {}".to_owned()));
        assert_eq!(screen.clipboard().as_deref(), Some("fn main() {}"));
    }
}
